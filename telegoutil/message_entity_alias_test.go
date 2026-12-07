package telegoutil

import (
	"testing"

	"github.com/mymmrac/telego"
)

func TestEntityCollectionBranchesDoNotShareEntities(t *testing.T) {
	base := Entity("text").Bold().Italic().Underline()

	code := base.Code()
	spoiler := base.Spoiler()

	if got := code.Entities()[3].Type; got != telego.EntityTypeCode {
		t.Fatalf("code branch last entity = %q, want %q", got, telego.EntityTypeCode)
	}
	if got := spoiler.Entities()[3].Type; got != telego.EntityTypeSpoiler {
		t.Fatalf("spoiler branch last entity = %q, want %q", got, telego.EntityTypeSpoiler)
	}
	if len(base.Entities()) != 3 {
		t.Fatalf("base entities = %d, want 3", len(base.Entities()))
	}
}
