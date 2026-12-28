package onepassword

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

var testUsernmae = "user123"
var testPassword = "Password2!"
var testOther = "Test Value"
var testTOTP = "154626"

func TestGeneratorRecipeCharacterSets(t *testing.T) {
	recipe := GeneratorRecipe{CharacterSets: []CharacterSet{Letters, Digits, Symbols}}
	if !recipe.ValidCharacterSets() {
		t.Fatal("expected all supported character sets to be valid")
	}
	data, err := json.Marshal(recipe)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"characterSets":["LETTERS","DIGITS","SYMBOLS"]}`
	if string(data) != want {
		t.Fatalf("got %s, want %s", data, want)
	}
}

func TestValidCharacterSets(t *testing.T) {
	for _, tc := range []struct {
		sets []CharacterSet
		want bool
	}{
		{nil, true},
		{[]CharacterSet{}, true},
		{[]CharacterSet{Letters}, true},
		{[]CharacterSet{Letters, "UNKNOWN"}, false},
		{[]CharacterSet{Letters, Digits, Symbols, Letters}, false},
	} {
		recipe := GeneratorRecipe{CharacterSets: tc.sets}
		if got := recipe.ValidCharacterSets(); got != tc.want {
			t.Errorf("ValidCharacterSets(%v) = %t, want %t", tc.sets, got, tc.want)
		}
	}
}

func TestItemGetValuePassword(t *testing.T) {
	login := testLogin()

	value := login.GetValue("password")
	if value != testPassword {
		t.Logf("Expected password %q, found %q", testPassword, value)
		t.FailNow()
	}

	value = login.GetValue(".password")
	if value != testPassword {
		t.Logf("Expected password %q, found %q", testPassword, value)
		t.FailNow()
	}
}

func TestItemGetValueOther(t *testing.T) {
	login := testLogin()

	value := login.GetValue("other")
	if value != testOther {
		t.Logf("Expected other value %q, found %q", testOther, value)
		t.FailNow()
	}

	value = login.GetValue("example.other")
	if value != testOther {
		t.Logf("Expected other value %q, found %q", testOther, value)
		t.FailNow()
	}
}

func TestItemGetValueMissingField(t *testing.T) {
	login := testLogin()

	value := login.GetValue("missing")
	if value != "" {
		t.Logf("Expected other value %q, found %q", "", value)
		t.FailNow()
	}
}

func TestItemGetTOTP(t *testing.T) {
	login := testLogin()

	for _, field := range login.Fields {
		if field.Type == "OTP" {
			if field.TOTP != "154626" {
				t.Logf("Expected other value %q, found %q", testTOTP, field.TOTP)
				t.FailNow()
			}
		}
	}
}

func testLogin() *Item {
	sectionUUID := uuid.New().String()
	return &Item{
		ID:    uuid.New().String(),
		Title: "Example Login",
		URLs: []ItemURL{
			{
				URL:     "example.com",
				Primary: true,
			},
		},
		Category: Login,
		Sections: []*ItemSection{
			{
				ID:    sectionUUID,
				Label: "example",
			},
		},
		Fields: []*ItemField{
			{
				ID:      "username",
				Type:    "STRING",
				Purpose: "USERNAME",
				Label:   "username",
				Value:   testUsernmae,
			},
			{
				ID:      "password",
				Type:    "CONCEALED",
				Purpose: "PASSWORD",
				Label:   "password",
				Value:   testPassword,
			},
			{
				ID: uuid.New().String(),
				Section: &ItemSection{
					ID: sectionUUID,
				},
				Type:  "STRING",
				Label: "other",
				Value: testOther,
			},
			{
				ID:    "TOTP_c624e90aae964fdaa829517c24",
				Type:  "OTP",
				Label: "one-time password",
				Value: "otpauth://totp/testop?secret=totpcode",
				TOTP:  "154626",
			},
		},
	}
}
