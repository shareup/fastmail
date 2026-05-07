package caldav

import (
	"bytes"
	"strings"
	"testing"

	rawcarddav "github.com/emersion/go-webdav/carddav"
)

func TestBuildVCardContactAndParse(t *testing.T) {
	card, err := BuildVCardContact(ContactData{
		GivenName:    "Alice",
		FamilyName:   "Example",
		Emails:       []string{"alice@example.test"},
		Phones:       []string{"+1-555-0100"},
		Organization: "Example Co",
		Title:        "Director",
		Note:         "Met at launch.",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	encoded, err := EncodeVCard(card)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !bytes.Contains(encoded, []byte("BEGIN:VCARD")) {
		t.Fatalf("encoded card = %q", string(encoded))
	}

	decoded, err := DecodeVCard(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	contact := ParseContact(rawcarddav.AddressObject{
		Path: "/dav/addressbooks/user/default/contact.vcf",
		ETag: "etag-1",
		Card: decoded,
	})

	if contact.ID == "" {
		t.Fatal("expected generated contact ID")
	}
	if contact.FullName != "Alice Example" {
		t.Fatalf("full name = %q", contact.FullName)
	}
	if contact.GivenName != "Alice" || contact.FamilyName != "Example" {
		t.Fatalf("name = %#v", contact)
	}
	if len(contact.Emails) != 1 || contact.Emails[0] != "alice@example.test" {
		t.Fatalf("emails = %#v", contact.Emails)
	}
	if len(contact.Phones) != 1 || contact.Phones[0] != "+1-555-0100" {
		t.Fatalf("phones = %#v", contact.Phones)
	}
}

func TestMergeContactDataPartialUpdate(t *testing.T) {
	card, err := BuildVCardContact(ContactData{
		GivenName:  "Alice",
		FamilyName: "Example",
		Emails:     []string{"alice@example.test"},
		Phones:     []string{"+1-555-0100"},
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	given := "Alicia"
	phones := []string{"+1-555-0199", "+1-555-0200"}
	merged, err := MergeContactData(card, ContactPatch{
		GivenName: &given,
		Phones:    &phones,
	})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}

	contact := ParseContact(rawcarddav.AddressObject{Path: "/cards/alice.vcf", Card: merged})
	if contact.GivenName != "Alicia" {
		t.Fatalf("given name = %q", contact.GivenName)
	}
	if contact.FamilyName != "Example" {
		t.Fatalf("family name = %q", contact.FamilyName)
	}
	if contact.FullName != "Alicia Example" {
		t.Fatalf("full name = %q", contact.FullName)
	}
	if len(contact.Emails) != 1 || contact.Emails[0] != "alice@example.test" {
		t.Fatalf("emails changed unexpectedly: %#v", contact.Emails)
	}
	if strings.Join(contact.Phones, ",") != "+1-555-0199,+1-555-0200" {
		t.Fatalf("phones = %#v", contact.Phones)
	}
}

func TestParseContactWithoutDisplayFields(t *testing.T) {
	card, err := DecodeVCard([]byte("BEGIN:VCARD\r\nVERSION:4.0\r\nUID:empty-contact\r\nEND:VCARD\r\n"))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	contact := ParseContact(rawcarddav.AddressObject{
		Path: "/cards/empty-contact.vcf",
		Card: card,
	})

	if contact.ID != "empty-contact" {
		t.Fatalf("id = %q", contact.ID)
	}
	if contact.FullName != "" {
		t.Fatalf("full name = %q", contact.FullName)
	}
}

func TestDecodeVCardRejectsNonVCard(t *testing.T) {
	_, err := DecodeVCard([]byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"))
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "vCard") {
		t.Fatalf("unexpected error: %v", err)
	}
}
