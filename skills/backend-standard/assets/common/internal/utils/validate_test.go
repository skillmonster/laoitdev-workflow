package utils

import (
	"errors"
	"strings"
	"testing"

	apperr "{module}/internal/errors"
)

// errors[].field is the name the client sent, whatever the input was bound from.
func TestValidateRequestFieldNames(t *testing.T) {
	var req struct {
		Body  string `json:"fullName" validate:"required"`
		Query string `query:"pageSize" validate:"required"`
		URI   string `uri:"itemId" validate:"required"`
		V2    string `params:"orderId" validate:"required"`
		Echo  string `param:"userId" validate:"required"`
		Form  string `form:"document_type" validate:"required"`
	}
	var ae *apperr.Error
	if err := ValidateRequest(NewValidator(), &req); !errors.As(err, &ae) || ae.Status() != 422 {
		t.Fatalf("got %v, want a typed 422", err)
	}
	want := []string{"fullName", "pageSize", "itemId", "orderId", "userId", "document_type"}
	if len(ae.Fields) != len(want) {
		t.Fatalf("%d fields, want %d", len(ae.Fields), len(want))
	}
	for i, f := range ae.Fields {
		if f.Field != want[i] {
			t.Errorf("field %d: %q, want %q", i, f.Field, want[i])
		}
	}
}

func TestValidateRequestText(t *testing.T) {
	type item struct {
		Note string `json:"note"`
	}
	type body struct {
		Password string            `json:"password" validate:"omitempty,maxbytes=72"`
		Search   string            `query:"search"`
		Nick     *string           `json:"nick"`
		Phone    Optional[string]  `json:"phone"`
		Items    []item            `json:"items"`
		Labels   map[string]string `json:"labels"`
		Raw      []byte            `json:"raw"`
	}
	nul, lao := "a\x00b", strings.Repeat("ກ", 25) // 25 letters, 75 bytes
	for field, req := range map[string]body{
		"":         {Password: lao[:72], Search: "ລາວ", Nick: &lao, Raw: []byte(nul)},
		"password": {Password: lao},
		"search":   {Search: "\xff"},
		"nick":     {Nick: &nul},
		"phone":    {Phone: Optional[string]{Set: true, Value: nul}},
		"note":     {Items: []item{{}, {Note: nul}}},
		"labels":   {Labels: map[string]string{"k": nul}},
	} {
		err := ValidateRequest(NewValidator(), &req)
		var ae *apperr.Error
		if field == "" {
			if err != nil {
				t.Errorf("good text refused: %v", err)
			}
		} else if !errors.As(err, &ae) || ae.Status() != 422 || len(ae.Fields) != 1 || ae.Fields[0].Field != field {
			t.Errorf("%s: %v, want one 422 on it", field, err)
		}
	}
}

func TestLikeContains(t *testing.T) {
	if got := LikeContains(`50%_\`); got != `%50\%\_\\%` {
		t.Errorf("got %s", got)
	}
}
