package request_test

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin/binding"

	"hrgo/backend/internal/modules/workspace/position/request"
)

func TestPositionLengths(t *testing.T) {
	name := strings.Repeat("က", 150)
	longName := name + "က"
	code := strings.Repeat("A", 50)

	cases := map[string]struct {
		input any
		valid bool
	}{
		"create at limit":        {request.CreatePositionRequest{PositionCode: code, PositionName: name}, true},
		"create name over limit": {request.CreatePositionRequest{PositionCode: code, PositionName: longName}, false},
		"create code over limit": {request.CreatePositionRequest{PositionCode: code + "A", PositionName: name}, false},
		"update at limit":        {request.UpdatePositionRequest{PositionName: &name}, true},
		"update over limit":      {request.UpdatePositionRequest{PositionName: &longName}, false},
		"update omitted":         {request.UpdatePositionRequest{}, true},
	}

	for label, tc := range cases {
		err := binding.Validator.ValidateStruct(tc.input)
		if (err == nil) != tc.valid {
			t.Errorf("%s: valid = %v, error = %v", label, tc.valid, err)
		}
	}
}
