package processing

import (
	"context"
	"testing"
)

// The two switches live in the settings the shield page already saves, so
// nothing a person chose before is lost.
func TestExtensionSwitches(t *testing.T) {
	service, _ := testService(t)
	ctx := context.Background()
	byID := map[string]func(bool) bool{}
	for _, ext := range service.Extensions() {
		sw := ext.Switch
		byID[ext.ID] = func(on bool) bool {
			if err := sw.Set(ctx, "u1", on); err != nil {
				t.Fatal(err)
			}
			return sw.On(ctx, "u1")
		}
	}

	if !byID[ShieldID](true) || !service.GetSettings(ctx, "u1").Privacy.Enabled {
		t.Fatal("the shield switch turns the shield on")
	}
	if !byID[CompressionID](true) || service.GetSettings(ctx, "u1").Compression.Level != "lossless" {
		t.Fatal("switching compression on picks the lossless level")
	}

	settings := service.GetSettings(ctx, "u1")
	settings.Compression.Level = "aggressive"
	if _, err := service.SaveSettings(ctx, "u1", settings); err != nil {
		t.Fatal(err)
	}
	byID[CompressionID](true)
	if level := service.GetSettings(ctx, "u1").Compression.Level; level != "aggressive" {
		t.Fatalf("a chosen level is kept, got %s", level)
	}
	if byID[CompressionID](false) || byID[ShieldID](false) {
		t.Fatal("both switch off")
	}
}

// Compression an admin took away does nothing, whatever the person had saved.
func TestUnavailableCompressionIsSkipped(t *testing.T) {
	service, _ := testService(t)
	offered := false
	service.CompressionAvailable = func(context.Context, string) bool { return offered }
	settings := DefaultSettings()
	settings.Compression.Level = "lossless"
	request := userMessage("Hello   \n\n\n\nworld")
	out, err := service.Apply(context.Background(), "u1", request, ApplyOptions{Settings: &settings})
	if err != nil {
		t.Fatal(err)
	}
	if out.Stats.Compression.Level != "off" || lastContent(out.Canonical) != lastContent(request) {
		t.Fatalf("compression ran while unavailable: %+v", out.Stats.Compression)
	}
	offered = true
	out, err = service.Apply(context.Background(), "u1", request, ApplyOptions{Settings: &settings})
	if err != nil {
		t.Fatal(err)
	}
	if lastContent(out.Canonical) != "Hello\n\nworld" {
		t.Fatalf("compression did not run: %q", lastContent(out.Canonical))
	}
}
