package appearance

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Prefix starts a theme copied by MiniMax Code. Parse also accepts the JSON
// without it.
const Prefix = "mcode-appearance-v1:"

// maxBytes bounds an imported theme and the preferences file.
const maxBytes = 64 << 10

// Parse reads a copied theme. Absent fields keep their defaults. Unknown,
// duplicate, and unsupported fields are errors, so an import never drops or
// guesses a setting.
func Parse(text string) (Config, error) {
	if len(text) > maxBytes {
		return Config{}, errors.New("appearance import exceeds 64 KiB")
	}
	c := Default()
	if err := decodeStrict([]byte(strings.TrimPrefix(strings.TrimSpace(text), Prefix)), &c); err != nil {
		return Config{}, err
	}
	return c.normalized()
}

// Encode writes c in the form MiniMax Code copies and imports.
func Encode(c Config) (string, error) {
	c, err := c.normalized()
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return Prefix + string(b), nil
}

// nullable names the members where null means something: a color override
// of null uses the theme pack's color.
var nullable = map[string]bool{"accent": true, "background": true, "foreground": true}

// decodeStrict decodes one JSON object into dst, which holds the defaults.
// Member names match exactly. It rejects what a lenient decoder resolves
// silently: unknown and duplicate members, and null outside a color
// override, which would reset a setting to its zero value.
func decodeStrict(b []byte, dst any) error {
	d := jsontext.NewDecoder(bytes.NewReader(b))
	for {
		tok, err := d.ReadToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if tok.Kind() == 'n' && !nullable[d.StackPointer().LastToken()] {
			return fmt.Errorf("unexpected null at %q", d.StackPointer())
		}
	}
	return json.Unmarshal(b, dst, json.RejectUnknownMembers(true))
}
