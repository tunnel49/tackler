package annotate_test

import (
	"bytes"
	"testing"

	"github.com/tunnel49/tackler/internal/annotate"
)

func TestAnErrorKeepsEveryLineInOneAnnotation(t *testing.T) {
	var b bytes.Buffer
	annotate.Error(&b, "can't list: ERROR: (gcloud.kms) PERMISSION_DENIED\n- 100% denied\n")
	if want := "::error::can't list: ERROR: (gcloud.kms) PERMISSION_DENIED%0A- 100%25 denied\n"; b.String() != want {
		t.Errorf("%q, want %q", b.String(), want)
	}
}

func TestSpanHoldsABacktick(t *testing.T) {
	for in, want := range map[string]string{
		"folders/456":  "`folders/456`",
		"folders/4`56": "`` folders/4`56 ``",
		"a``b":         "``` a``b ```",
	} {
		if got := annotate.Span(in); got != want {
			t.Errorf("Span(%q) = %q, want %q", in, got, want)
		}
	}
}
