package sharedtemplates

import (
	"slices"
	"testing"
)

// TestValidTag tests tag names and directives against Metarr's tags.
func TestValidTag(t *testing.T) {
	for tag, want := range map[string]bool{
		"year":              true,
		"year:yy":           true,
		" Year : YYYY ":     true,
		"year:yyy":          false,
		"year:":             true, // Empty directive means the default.
		"month":             true,
		"month:number":      true,
		"month:abbreviated": true,
		"month:WORD":        true,
		"month:short":       false,
		"day":               true,
		"day:number":        false, // Day takes no directives.
		"video_title:yy":    false,
		"channel_name":      false, // Not a Metarr tag.
		"nope":              false,
	} {
		if got := ValidTag(tag, MetarrTemplateTags); got != want {
			t.Errorf("ValidTag(%q) = %v, want %v", tag, got, want)
		}
	}
}

// TestDescribeTags tests the supported tags list shown in errors.
func TestDescribeTags(t *testing.T) {
	got := DescribeTags(MetarrTemplateTags)
	for _, want := range []string{"day", "month[:abbreviated|number|word]", "year[:yy|yyyy]"} {
		if !slices.Contains(got, want) {
			t.Errorf("DescribeTags() = %v, missing %q", got, want)
		}
	}
	if !slices.IsSorted(got) {
		t.Errorf("DescribeTags() = %v, not sorted", got)
	}
}

// TestSplit tests strings split into text and tags, with stray delimiters reported and unclosed tags kept as text.
func TestSplit(t *testing.T) {
	tests := []struct {
		in    string
		want  []Part
		stray bool
	}{
		{"", nil, false},
		{"/media", []Part{{Text: "/media"}}, false},
		{"/media/{{year}}/{{ month:word }}", []Part{{Text: "/media/"}, {Text: "year", IsTag: true}, {Text: "/"}, {Text: " month:word ", IsTag: true}}, false},
		{"{{year}}{{day}}", []Part{{Text: "year", IsTag: true}, {Text: "day", IsTag: true}}, false},
		{"{{}}", []Part{{IsTag: true}}, false},
		{"/a/{{year", []Part{{Text: "/a/{{year"}}, true},
		{"/a/year}}", []Part{{Text: "/a/year}}"}}, true},
		{"/a}}x{{year}}", []Part{{Text: "/a}}x"}, {Text: "year", IsTag: true}}, true},
		{"}}{{", []Part{{Text: "}}{{"}}, true},
		{"{{a{{b}}", []Part{{Text: "a{{b", IsTag: true}}, true},
		{"{{year}}}}{{", []Part{{Text: "year", IsTag: true}, {Text: "}}{{"}}, true},
		{"}{{year}}}", []Part{{Text: "}"}, {Text: "year", IsTag: true}, {Text: "}"}}, false},
	}
	for _, tt := range tests {
		got, stray := Split(tt.in)
		if !slices.Equal(got, tt.want) || stray != tt.stray {
			t.Errorf("Split(%q) = %+v, %t; want %+v, %t", tt.in, got, stray, tt.want, tt.stray)
		}
	}
}
