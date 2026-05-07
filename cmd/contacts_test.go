package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/caldav"
)

func TestRunContactsListFormatsAndFields(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks: []caldav.AddressBook{{Path: "/ab/default/", Name: "Contacts"}},
		contacts: []caldav.Contact{
			{ID: "alice", FullName: "Alice Example", GivenName: "Alice", FamilyName: "Example", Emails: []string{"alice@example.test"}},
			{ID: "bob", FullName: "Bob Example", Emails: []string{"bob@example.test"}},
		},
	}
	var out bytes.Buffer

	err := runContactsList(mock, &out, io.Discard, contactsListOptions{
		format: FormatJSON,
		fields: []string{"id", "fullName", "emails"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), `"id": "alice"`) || !strings.Contains(out.String(), `"emails": [`) {
		t.Fatalf("stdout = %q", out.String())
	}
	if strings.Contains(out.String(), "givenName") {
		t.Fatalf("fields were not limited: %q", out.String())
	}
}

func TestRunContactsListEmpty(t *testing.T) {
	mock := &mockCalDAVClient{addressBooks: []caldav.AddressBook{{Path: "/ab/empty/", Name: "Empty"}}}
	var out, stderr bytes.Buffer

	err := runContactsList(mock, &out, &stderr, contactsListOptions{format: FormatPlain, addressBook: "Empty"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.String() != "" {
		t.Fatalf("stdout = %q", out.String())
	}
	if !strings.Contains(stderr.String(), "No contacts found") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunContactsShowJSON(t *testing.T) {
	mock := &mockCalDAVClient{contact: &caldav.Contact{ID: "alice", FullName: "Alice Example", Emails: []string{"alice@example.test"}}}
	var out bytes.Buffer

	err := runContactsShow(mock, &out, io.Discard, "alice", contactsShowOptions{format: FormatJSON})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), `"fullName": "Alice Example"`) {
		t.Fatalf("stdout = %q", out.String())
	}
}

func TestRunContactsCreateSuccess(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks:     []caldav.AddressBook{{Path: "/ab/default/", Name: "Contacts"}},
		createdContactID: "contact-123",
	}
	var out bytes.Buffer

	err := runContactsCreate(mock, &out, io.Discard, contactsCreateOptions{
		givenName:  "Alice",
		familyName: "Example",
		emails:     []string{"alice@example.test"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out.String()) != "contact-123" {
		t.Fatalf("stdout = %q", out.String())
	}
	if mock.createdContactPath != "/ab/default/" {
		t.Fatalf("address book = %q", mock.createdContactPath)
	}
	if mock.createdContactData == nil || mock.createdContactData.GivenName != "Alice" {
		t.Fatalf("created data = %#v", mock.createdContactData)
	}
}

func TestRunContactsCreateInputJSONAndDryRun(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer

	err := runContactsCreate(mock, io.Discard, &stderr, contactsCreateOptions{
		inputJSON: `{"givenName":"Alice","familyName":"Example","emails":["alice@example.test"]}`,
		dryRun:    true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdContactData != nil {
		t.Fatal("CreateContact should not be called")
	}
	if !strings.Contains(stderr.String(), "Would create contact") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunContactsCreateInputJSONRejectsUnknownField(t *testing.T) {
	err := runContactsCreate(&mockCalDAVClient{}, io.Discard, io.Discard, contactsCreateOptions{
		inputJSON: `{"givenName":"Alice","bogus":true}`,
		dryRun:    true,
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid --input-json") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunContactsUpdatePartial(t *testing.T) {
	given := "Alicia"
	mock := &mockCalDAVClient{}

	err := runContactsUpdate(mock, io.Discard, io.Discard, "alice", contactsUpdateOptions{givenName: &given})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.updatedContactID != "alice" {
		t.Fatalf("updated id = %q", mock.updatedContactID)
	}
	if mock.updatedContactPatch == nil || mock.updatedContactPatch.GivenName == nil || *mock.updatedContactPatch.GivenName != "Alicia" {
		t.Fatalf("patch = %#v", mock.updatedContactPatch)
	}
}

func TestRunContactsUpdateDryRun(t *testing.T) {
	given := "Alicia"
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer

	err := runContactsUpdate(mock, io.Discard, &stderr, "alice", contactsUpdateOptions{
		givenName: &given,
		dryRun:    true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.updatedContactPatch != nil {
		t.Fatal("UpdateContact should not be called")
	}
	if !strings.Contains(stderr.String(), "Would update contact alice") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunContactsDeleteConfirmationAndForce(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runContactsDelete(mock, strings.NewReader(""), io.Discard, []string{"alice"}, "", false, false, func() bool { return false })
	if err == nil {
		t.Fatal("expected non-interactive confirmation error")
	}
	if mock.deletedContactID != "" {
		t.Fatal("DeleteContact should not be called")
	}

	err = runContactsDelete(mock, strings.NewReader(""), io.Discard, []string{"alice"}, "", true, false, func() bool { return false })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedContactID != "alice" {
		t.Fatalf("deleted id = %q", mock.deletedContactID)
	}
}

func TestRunContactsDeleteDryRun(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer

	err := runContactsDelete(mock, strings.NewReader(""), &stderr, []string{"alice"}, "", false, true, func() bool { return false })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedContactID != "" {
		t.Fatal("DeleteContact should not be called")
	}
	if !strings.Contains(stderr.String(), "Would delete contact alice") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunContactsImportExport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "alice.vcf")
	data := "BEGIN:VCARD\r\nVERSION:4.0\r\nUID:alice\r\nFN:Alice Example\r\nN:Example;Alice;;;\r\nEMAIL:alice@example.test\r\nEND:VCARD\r\n"
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	mock := &mockCalDAVClient{
		addressBooks:      []caldav.AddressBook{{Path: "/ab/default/", Name: "Contacts"}},
		importedContactID: "alice",
		exportContactData: []byte(data),
	}
	var out bytes.Buffer

	err := runContactsImport(mock, &out, io.Discard, path, "", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out.String()) != "alice" {
		t.Fatalf("stdout = %q", out.String())
	}

	out.Reset()
	err = runContactsExport(mock, &out, io.Discard, "alice", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "BEGIN:VCARD") {
		t.Fatalf("export stdout = %q", out.String())
	}
}

func TestRunContactsRejectsInvalidInput(t *testing.T) {
	tests := []string{"../alice", "alice?x=1", "alice#frag", "alice%252e", "ali\x00ce"}
	for _, id := range tests {
		err := runContactsShow(&mockCalDAVClient{}, io.Discard, io.Discard, id, contactsShowOptions{format: FormatPlain})
		if err == nil {
			t.Fatalf("expected invalid input error for %q", id)
		}
	}
}

func TestRunContactsImportRejectsUnsafePath(t *testing.T) {
	err := runContactsImport(&mockCalDAVClient{}, io.Discard, io.Discard, "../evil.vcf", "", true)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid file path") {
		t.Fatalf("unexpected error: %v", err)
	}
}
