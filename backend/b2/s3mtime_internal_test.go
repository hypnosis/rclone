package b2

import (
	"github.com/rclone/rclone/backend/b2/api"
	"testing"
	"time"
)

func TestParseS3Mtime(t *testing.T) {
	got, ok := parseS3Mtime("1732881234.123456789")
	if !ok || !got.Equal(time.Unix(1732881234, 123456789)) {
		t.Fatalf("got %v %v", got, ok)
	}
	got, ok = parseS3Mtime("1732881234.5")
	if !ok || !got.Equal(time.Unix(1732881234, 500000000)) {
		t.Fatalf("got %v %v", got, ok)
	}
	if _, ok = parseS3Mtime(""); ok {
		t.Fatal("empty must fail")
	}
	if _, ok = parseS3Mtime("abc"); ok {
		t.Fatal("garbage must fail")
	}
	o := &Object{}
	if err := o.decodeMetaDataRaw("id", "none", 1, api.Timestamp{}, map[string]string{"mtime": "1732881234.25"}, ""); err != nil {
		t.Fatal(err)
	}
	if !o.modTime.Equal(time.Unix(1732881234, 250000000)) {
		t.Fatalf("modTime %v", o.modTime)
	}
}
