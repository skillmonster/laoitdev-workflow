#!/usr/bin/env bash
# Build and test the Go code this plugin hands out, on every framework at once: the starters, the
# listings in the backend skills (auth in its three models, CRUD and upload handlers, the package
# architecture) on both response standards, and the observability files. A listing is a ```go block whose first line is a file path.
# Usage: test-starters.sh [--db] [fiber-v2|fiber-v3|echo-v5 ...]   (default: all three, in parallel)
# --db also runs the SQL of the listings against throwaway MySQL and PostgreSQL containers (docker), and
# builds one framework only by default, because the SQL is the same on every framework.
# Needs go, python3 and the network or a filled module cache. The work folder is kept, and its path printed, only on failure.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
db=""; if [ "${1:-}" = --db ]; then db=1; shift; fi
if [ $# -eq 0 ]; then if [ -n "$db" ]; then set -- fiber-v3; else set -- fiber-v2 fiber-v3 echo-v5; fi; fi
work="$(mktemp -d "${TMPDIR:-/tmp}/starters.XXXXXX")"

variants="jwt session oidc package auth_package jwt_pg session_pg oidc_pg package_pg auth_package_pg crud crud_pg"
# The same listings on the coded response standard, through the table of response-coded.md. No _pg: the
# answers do not depend on the engine.
coded="jwt_coded session_coded oidc_coded package_coded auth_package_coded crud_coded"

one() { # one <framework>: a module with one full copy of the starter per variant
  local fw=$1 dir="$work/$1" http v engine
  case "$fw" in echo-v5) http=http-echo ;; *) http=http-fiber ;; esac
  mkdir -p "$dir"
  for v in $variants; do
    case "$v" in *_pg) engine=postgres ;; *) engine=mysql ;; esac
    bash "$root/tools/scaffold-be.sh" "$dir/$v" "app/$v" "$fw" "$engine" >/dev/null
  done
  bash "$root/tools/scaffold-be.sh" "$work/$fw-starter" app/STARTER "$fw" mysql >/dev/null # to tell a sample from a starter file
  for v in $coded; do bash "$root/tools/scaffold-be.sh" "$dir/$v" "app/$v" "$fw" mysql coded >/dev/null; done
  # The auth task replaces the starter's Auth() stub call in main; internal/wiring stands for the new main.
  for v in jwt session oidc auth_package jwt_pg session_pg oidc_pg auth_package_pg jwt_coded session_coded oidc_coded auth_package_coded; do rm "$dir/$v/cmd/api/main.go"; done
  python3 - "$root" "$dir" "$fw" "$http" <<'PY'
import os, re, sys
root, out, fw, http = sys.argv[1:]
S = root + '/skills/'
A = S + 'backend-auth/references/'
def v2(s):  # the table of references/fiber-v2.md
    for a, b in [('gofiber/fiber/v3', 'gofiber/fiber/v2'), ('c fiber.Ctx', 'c *fiber.Ctx'), ('c.Bind().Body(', 'c.BodyParser('),
                 ('c.Bind().Query(', 'c.QueryParser('), ('c.Context()', 'c.UserContext()'), ('c.SetContext(', 'c.SetUserContext(')]:
        s = s.replace(a, b)
    s = re.sub(r'app\.Test\(req, fiber\.TestConfig\{.*?\}\)', 'app.Test(req, -1)', s)
    return s.replace('\t"net/http"\n\t"time"\n\n\t"github.com/gofiber', '\t"net/http"\n\n\t"github.com/gofiber')
def put(variant, rel, code):
    if fw == 'fiber-v2': code = v2(code)
    p = f'{out}/{variant}/{rel}'; os.makedirs(os.path.dirname(p), exist_ok=True)
    open(p, 'w').write(code.replace('{module}', 'app/' + variant))
def listings(md, variant, skip=()):
    found = 0
    for block in re.findall(r'(?ms)^```go\n(.*?)^```', open(md).read()):
        m = re.match(r'// (\S+\.go)\n', block)
        if m and re.search(r'(?m)^package ', block) and m.group(1) not in skip:
            if variant.startswith('oidc'): block = re.sub(r'.*authH\.RegisterPublic\(.*\n', '', block)
            put(variant, m.group(1), block); found += 1
    if not found: sys.exit(f'no listing found in {md}')
def tree(src, variant):
    for d, _, files in os.walk(src):
        for f in files: put(variant, os.path.relpath(os.path.join(d, f), src), open(os.path.join(d, f)).read())
def wiring(variant, body, packages):
    app = {'echo-v5': '*echo.Echo'}.get(fw, '*fiber.App')
    imp = {'fiber-v2': 'github.com/gofiber/fiber/v2', 'fiber-v3': 'github.com/gofiber/fiber/v3', 'echo-v5': 'github.com/labstack/echo/v5'}[fw]
    pg = variant.endswith('_pg')
    pool = '*pgxpool.Pool' if pg else '*sql.DB'
    third = sorted(['github.com/go-playground/validator/v10', 'go.uber.org/zap', imp] + (['github.com/jackc/pgx/v5/pgxpool'] if pg else []))
    code = 'package wiring\n\nimport (\n\t"context"\n%s\t"time"\n\n%s\n%s)\n\n' % ('' if pg else '\t"database/sql"\n', ''.join('\t"%s"\n' % x for x in third), ''.join('\t"{module}/%s"\n' % p for p in packages))
    code += 'type config struct {\n\tJWTSecret            string\n\tTokenTTL, SessionTTL time.Duration\n}\n\n'
    extra = ', verifier *utils.OIDCVerifier' if variant.startswith('oidc') else ''
    put(variant, 'internal/wiring/wiring.go', code + f'func wire(ctx context.Context, logger *zap.Logger, app {app}, db {pool}, cfg *config, validate *validator.Validate{extra}) {{\n{body}}}\n')
def section(md, title):
    return re.search(r'(?ms)^## ' + title + r'.*?^```go\n(.*?)^```', open(md).read()).group(1)
T = root + '/tools/testdata/starters/'
def dbtest(variant, package, model):  # the integration tests of --db
    engine = 'postgres' if variant.endswith('_pg') else 'mysql'
    d = 'internal/' + package + '/'
    code = open(T + f'db/{engine}/db_test.go').read().replace('package PKG', 'package ' + package)
    if package == 'booking':
        if engine == 'mysql': code = code.replace('import (\n', 'import (\n\t"context"\n')
        code += open(T + f'db/{engine}/booking.txt').read()
    put(variant, d + 'db_integration_test.go', code)
    for f in os.listdir(T + 'sql/' + model) if model else []: put(variant, d + f, open(T + f'sql/{model}/{f}').read())
REPO = 'internal/repository/user_repository.go'
for name, model in [('jwt', 'jwt-hs256'), ('session', 'session-db'), ('oidc', 'oidc-jwks')]:
    for variant in (name, name + '_pg'):
        if name != 'oidc': listings(S + 'backend-auth/SKILL.md', variant)
        listings(A + model + '.md', variant, skip=(REPO,) if variant != name else ())
        if variant != name:
            put(variant, REPO, re.search(r'(?ms)^## [^\n]*\(`' + model + r'`\)\n+```go\n(.*?)^```', open(A + 'postgres.md').read()).group(1))
        listings(f'{A}{http}/shared.md', variant)
        listings(f'{A}{http}/{model}.md', variant)
        wiring(variant, section(A + model + '.md', 'Wiring'), ['internal', 'internal/handlers', 'internal/middleware', 'internal/repository'] + {'jwt': ['internal/service'], 'session': ['internal/service', 'internal/utils'], 'oidc': ['internal/utils']}[name])
        dbtest(variant, 'repository', name)
    for variant, engine in ((name, 'MySQL'), (name + '_pg', 'Postgres')):
        def sql(text): return re.search(r'(?ms)^```sql\n-- ' + engine + r'[^\n]*\n(.*?)^```', text).group(1)
        own, oidc = open(A + 'users-migration.md').read().split('\n## OIDC\n')
        put(variant, 'migrations/002_users.sql', sql(oidc if name == 'oidc' else own))
        if name == 'session': put(variant, 'migrations/sessions.sql', sql(open(A + model + '.md').read()))
# references/arch-package.md of backend-auth: the session model again, through the renames of its table
def moved(src, variant, old, new, package, subs):
    code = open(f'{out}/{src}/{old}').read().replace(f'app/{src}/', '{module}/')
    code = re.sub(r'(?m)^package \w+$', 'package ' + package, code, count=1)
    for a, b in subs:
        assert re.search(a, code), (old, a)
        code = re.sub(a, b, code)
    p = f'{out}/{variant}/{new}'; os.makedirs(os.path.dirname(p), exist_ok=True)
    open(p, 'w').write(code.replace('{module}', 'app/' + variant))
own = (r'\t"\{module\}/internal/models"\n', ''), (r'\bmodels\.', '')
to_auth = (r'internal/models"', 'internal/auth"'), (r'\bmodels\.', 'auth.')
for suffix in ('', '_pg'):
    src, v = 'session' + suffix, 'auth_package' + suffix
    def mv(old, new, package, *subs): moved(src, v, old, new, package, subs)
    for f in ('auth_context', 'token'): mv(f'internal/utils/{f}.go', f'internal/utils/{f}.go', 'utils')
    for f in ('roles', 'login_limit'): mv(f'internal/middleware/{f}.go', f'internal/middleware/{f}.go', 'middleware')
    mv('internal/models/auth.go', 'internal/auth/auth.go', 'auth')
    mv('internal/service/auth_service.go', 'internal/auth/service.go', 'auth', *own, ('AuthRepository', 'Repository'), ('AuthService', 'Service'))
    mv(REPO, 'internal/auth/sql.go', 'auth', *own, (r'NewUserRepository\((.*?)\) \*UserRepository', r'NewRepository(\1) Repository'), (r'\bUserRepository', 'repository'))
    mv('internal/middleware/auth.go', 'internal/middleware/auth.go', 'middleware', *to_auth)
    mv('internal/handlers/auth_handler.go', 'internal/server/auth.go', 'server', *to_auth, (r'\t"\{module\}/internal/service"\n', ''), (r'\t"github.com/go-playground/validator/v10"\n', ''),
       (r'(?s)type AuthHandler struct.*?(?=// RegisterPublic)', ''), (r'h \*AuthHandler', 's *Server'), (r'\bh\.service', 's.auth'), (r'\bh\.', 's.'),
       ('RegisterPublic', 'authPublicRoutes'), ('Register', 'authRoutes'), *((r'(\) |s\.)' + n + r'\b', r'\1' + n.lower()) for n in ('Login', 'Logout', 'Profile')))
    mv('internal/handlers/auth_server_test.go', 'internal/server/auth_server_test.go', 'server', *to_auth)
    mv('internal/handlers/auth_handler_test.go', 'internal/server/auth_test.go', 'server', *to_auth, (r'\t"\{module\}/internal/(handlers|service)"\n', ''), ('service.NewAuthService', 'auth.NewService'),
       (r'h := handlers.NewAuthHandler\(svc, (.*)\)', r's := New(\1, svc)'), ('h.RegisterPublic, h.Register', 's.authPublicRoutes, s.authRoutes'))
    md = open(S + 'backend-standard/references/' + ('echo-v5.md' if fw == 'echo-v5' else 'fiber-v3.md')).read()
    code = re.search(r'(?ms)^```go\n(// internal/server/server\.go\n.*?)^```', md).group(1)
    for a, b in (('internal/booking', 'internal/auth'), ('booking.Service', 'auth.Service'), ('booking  *', 'auth     *'), ('booking: b', 'auth: b'), ('s.bookingRoutes(api)', 's.authRoutes(api)'),
                 ('\tapi := app.Group(', '\ts.authPublicRoutes(app.Group("/api/v1"))\n\tapi := app.Group(')):
        assert a in code, a
        code = code.replace(a, b)
    put(v, 'internal/server/server.go', code)
    wiring(v, '\tsvc := auth.NewService(auth.NewRepository(db), cfg.SessionTTL)\n\tserver.New(validate, svc).Install(app, middleware.Auth(svc))\n\tgo svc.SweepExpired(utils.WithLogger(ctx, logger), time.Hour)\n',
           ['internal/auth', 'internal/middleware', 'internal/server', 'internal/utils'])
    for f in ('002_users.sql', 'sessions.sql'): mv('migrations/' + f, 'migrations/' + f, '')
    dbtest(v, 'auth', '')
    mv('internal/repository/user_repository_integration_test.go', 'internal/auth/service_integration_test.go', 'auth', ('NewUserRepository', 'NewRepository'))
listings(S + f'backend-crud/references/{http}.md', 'jwt')
listings(S + f'backend-file-upload/references/{http}.md', 'jwt')
tree(T + 'crud', 'jwt')
for variant, engine in (('crud', 'mysql'), ('crud_pg', 'postgres')):
    for md in ('service', engine, http): listings(S + f'backend-crud/references/{md}.md', variant)
    tree(T + 'crud_unit', variant)
    dbtest(variant, 'repository', 'crud')
tree(T + 'pgx', 'crud_pg')
B = S + 'backend-standard/references/'
for variant in ('package', 'package_pg'):
    listings(B + 'arch-package.md', variant, skip=('internal/booking/service.go', 'internal/booking/sql.go') if variant == 'package_pg' else ())
    if variant == 'package_pg': listings(S + 'backend-postgres/references/arch-package.md', variant)
    listings(B + ('echo-v5.md' if fw == 'echo-v5' else 'fiber-v3.md'), variant)
    wiring(variant, '\tserver.New(validate, booking.NewService(db)).Install(app, middleware.Auth())\n', ['internal/booking', 'internal/middleware', 'internal/server'])
    dbtest(variant, 'booking', 'package')
    for part in ('common', fw): tree(f'{S}observability/assets/go/{part}', variant)
    d = f'{out}/{variant}/internal/database/'
    if variant == 'package_pg': os.replace(d + 'tracing_postgres.go', d + 'tracing.go')
    else: os.remove(d + 'tracing_postgres.go'); os.remove(d + 'tracing_postgres_test.go')
# The coded variants: each classic one again, every file the scaffold did not write, through the table of
# response-coded.md. A call the table misses does not compile.
CODED = B + 'response-coded.md'
table = re.search(r'(?ms)^## From a classic sample to coded\n.*?^(\|.*?)^$', open(CODED).read()).group(1)
rows = re.findall(r'(?m)^\| `(.+?)`(?: \(.*?\))? \| `(.+?)` \|$', table)
assert len(rows) == table.count('\n') - 2, 'a row of the table does not parse'
def coded(s):
    for a, b in rows:
        s = re.sub(re.escape(a).replace(re.escape('"..."'), '"[^"]*"'), lambda _: b, s)
    s = re.sub(r'utils\.ValidateRequest\((\w\.validate, &\w+)\)', r'utils.ValidateAs(\1, apperr.UserValidationFailed)', s)
    if 'apperr.' in s and '/internal/errors"' not in s: s = re.sub(r'(?m)^(\t"app/\w+/internal/)', r'\tapperr "app/CODED/internal/errors"\n\1', s, count=1)
    return s
# what the tests expect of an answer, where it differs
EXPECT = [('"code":"BAD_REQUEST"', '"code":"4000000"'), ('"code":"NOT_FOUND"', '"code":"4040100"'), ('200, `deleted`', '200, `USER_DELETED`')]
def starter(rel, code):
    p = f'{out}-starter/{rel}'
    return os.path.exists(p) and open(p).read() == code
for v in ('jwt', 'session', 'oidc', 'package', 'auth_package', 'crud'):
    for d, _, files in os.walk(f'{out}/{v}'):
        for f in files:
            src = os.path.join(d, f); rel = os.path.relpath(src, f'{out}/{v}')
            dst = f'{out}/{v}_coded/{rel}'
            code = open(src).read()
            if starter(rel, code.replace(f'app/{v}/', 'app/STARTER/').replace(f'app/{v}"', 'app/STARTER"')): continue
            if f.endswith('_test.go'):
                for a, b in EXPECT: code = code.replace(a, b)
            if f.endswith('.go'): code = coded(code).replace('app/CODED/', f'app/{v}/').replace(f'app/{v}/', f'app/{v}_coded/')
            os.makedirs(os.path.dirname(dst), exist_ok=True); open(dst, 'w').write(code)
    listings(CODED, v + '_coded')
samples = ''.join(open(os.path.join(d, f)).read() for d, _, fs in os.walk(S) for f in fs if f.endswith('.md') and 'response-' not in f)
stale = [a for a, _ in rows if not re.search(re.escape(a).replace(re.escape('"..."'), '"[^"]*"'), samples)]
assert not stale, f'rows of response-coded.md that match no sample: {stale}'
PY
  cd "$dir"
  go mod init app 2>/dev/null
  go mod tidy >tidy.log 2>&1 || { cat tidy.log; return 1; }
  bash "$root/tools/check-framework.sh" . || return 1
  for v in $coded; do python3 "$root/tools/check-response.py" "$v" coded || return 1; done
  go vet ./... && go vet -tags integration ./... || return 1
  gofmt -w auth_package auth_package_pg $coded # renames move imports; the listings themselves are checked as written
  local fmt; fmt=$(gofmt -l .); [ -z "$fmt" ] || { echo "not gofmt'd: $fmt"; return 1; }
  go test ./... 2>&1 | grep -v 'no test files' || return 1
  [ -n "$db" ] || return 0
  local pids="" p bad=0
  for v in $variants; do ( sql "$v" ) & pids="$pids $!"; done
  for p in $pids; do wait "$p" || bad=1; done
  return $bad
}

sql() { # sql <variant>: its integration tests, in a database of its own
  export DB_HOST=127.0.0.1 DB_NAME="t_$1" DB_PASSWORD=test
  case "$1" in
    *_pg) export DB_PORT=$pg_port DB_USER=postgres; docker exec "$pg" createdb -U postgres "$DB_NAME" ;;
    *) export DB_PORT=$my_port DB_USER=root; docker exec -e MYSQL_PWD=test "$my" mysql -uroot -e "CREATE DATABASE $DB_NAME" ;;
  esac || return 1
  local dir=repository; case "$1" in package*) dir=booking ;; auth_package*) dir=auth ;; esac
  go test -tags integration -count=1 -timeout 60s "./$1/internal/$dir" 2>&1 | sed "s/^/$1: /"
}

if [ -n "$db" ]; then
  my="starters-my-$$" pg="starters-pg-$$"
  trap 'docker rm -f -v "$my" "$pg" >/dev/null 2>&1 || true' EXIT
  docker run -d --name "$my" -e MYSQL_ROOT_PASSWORD=test -p 127.0.0.1::3306 mysql:8.4 >/dev/null
  docker run -d --name "$pg" -e POSTGRES_PASSWORD=test -p 127.0.0.1::5432 postgres:17 >/dev/null
  my_port=$(docker port "$my" 3306 | head -1 | sed 's/.*://') pg_port=$(docker port "$pg" 5432 | head -1 | sed 's/.*://')
  for _ in $(seq 1 60); do # over TCP: both images first start a private server for their own setup
    docker exec -e MYSQL_PWD=test "$my" mysql -h127.0.0.1 -uroot -e 'SELECT 1' >/dev/null 2>&1 && docker exec "$pg" pg_isready -h 127.0.0.1 -q && break
    sleep 1
  done
fi

pids=""; for fw in "$@"; do ( one "$fw" ) >"$work/$fw.log" 2>&1 & pids="$pids $!:$fw"; done
fail=0
for p in $pids; do
  if wait "${p%%:*}"; then echo "ok    ${p#*:}"; [ -z "$db" ] || grep -E '^[a-z_]+: ok' "$work/${p#*:}.log"; else echo "FAIL  ${p#*:}"; cat "$work/${p#*:}.log"; fail=1; fi
done
if [ $fail = 0 ]; then
  rm -rf "${work:?}"
  echo "OK: every listing builds and passes on: $*"
else
  echo "work folder: $work"
fi
exit $fail
