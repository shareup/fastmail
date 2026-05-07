package caldav

import (
	"bytes"
	"fmt"
	"path"
	"strings"

	"github.com/emersion/go-vcard"
	rawcarddav "github.com/emersion/go-webdav/carddav"
	"github.com/google/uuid"
)

// BuildVCardContact creates a vCard 4.0 card from ContactData.
func BuildVCardContact(data ContactData) (vcard.Card, error) {
	if err := validateContactData(data); err != nil {
		return nil, err
	}

	card := make(vcard.Card)
	card.SetValue(vcard.FieldVersion, "4.0")
	card.SetValue(vcard.FieldUID, uuid.New().String())
	applyContactData(card, data)
	return card, nil
}

func validateContactData(data ContactData) error {
	if strings.TrimSpace(data.FullName) == "" &&
		strings.TrimSpace(data.GivenName) == "" &&
		strings.TrimSpace(data.FamilyName) == "" &&
		len(data.Emails) == 0 &&
		len(data.Phones) == 0 {
		return fmt.Errorf("at least one name, email, or phone is required")
	}
	for _, email := range data.Emails {
		if strings.TrimSpace(email) == "" {
			return fmt.Errorf("email cannot be empty")
		}
	}
	for _, phone := range data.Phones {
		if strings.TrimSpace(phone) == "" {
			return fmt.Errorf("phone cannot be empty")
		}
	}
	return nil
}

func applyContactData(card vcard.Card, data ContactData) {
	card.SetName(&vcard.Name{
		FamilyName: strings.TrimSpace(data.FamilyName),
		GivenName:  strings.TrimSpace(data.GivenName),
	})

	fullName := strings.TrimSpace(data.FullName)
	if fullName == "" {
		fullName = contactDisplayName(data.GivenName, data.FamilyName, data.Emails, data.Phones)
	}
	card.SetValue(vcard.FieldFormattedName, fullName)

	setVCardValues(card, vcard.FieldEmail, data.Emails)
	setVCardValues(card, vcard.FieldTelephone, data.Phones)
	setOptionalVCardValue(card, vcard.FieldOrganization, data.Organization)
	setOptionalVCardValue(card, vcard.FieldTitle, data.Title)
	setOptionalVCardValue(card, vcard.FieldNote, data.Note)
}

func contactDisplayName(given, family string, emails, phones []string) string {
	parts := []string{}
	if strings.TrimSpace(given) != "" {
		parts = append(parts, strings.TrimSpace(given))
	}
	if strings.TrimSpace(family) != "" {
		parts = append(parts, strings.TrimSpace(family))
	}
	if len(parts) > 0 {
		return strings.Join(parts, " ")
	}
	if len(emails) > 0 {
		return emails[0]
	}
	if len(phones) > 0 {
		return phones[0]
	}
	return ""
}

func setOptionalVCardValue(card vcard.Card, field, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		delete(card, field)
		return
	}
	card.SetValue(field, value)
}

func setVCardValues(card vcard.Card, field string, values []string) {
	delete(card, field)
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			card.AddValue(field, value)
		}
	}
}

// ParseContact converts a CardDAV AddressObject into the CLI contact type.
func ParseContact(obj rawcarddav.AddressObject) Contact {
	card := obj.Card
	name := card.Name()
	contact := Contact{
		ID:           contactID(card, obj.Path),
		Path:         obj.Path,
		FullName:     card.PreferredValue(vcard.FieldFormattedName),
		Emails:       card.Values(vcard.FieldEmail),
		Phones:       card.Values(vcard.FieldTelephone),
		Organization: card.PreferredValue(vcard.FieldOrganization),
		Title:        card.PreferredValue(vcard.FieldTitle),
		Note:         card.PreferredValue(vcard.FieldNote),
		ETag:         obj.ETag,
	}
	if name != nil {
		contact.GivenName = name.GivenName
		contact.FamilyName = name.FamilyName
	}
	if contact.FullName == "" {
		contact.FullName = contactDisplayName(contact.GivenName, contact.FamilyName, contact.Emails, contact.Phones)
	}
	return contact
}

func contactID(card vcard.Card, objectPath string) string {
	if uid := strings.TrimSpace(card.Value(vcard.FieldUID)); uid != "" {
		return uid
	}
	base := path.Base(objectPath)
	return strings.TrimSuffix(base, path.Ext(base))
}

// MergeContactData applies a partial update to a contact card.
func MergeContactData(card vcard.Card, patch ContactPatch) (vcard.Card, error) {
	if card == nil {
		return nil, fmt.Errorf("vCard is empty")
	}
	if _, ok := card[vcard.FieldVersion]; !ok {
		card.SetValue(vcard.FieldVersion, "4.0")
	}

	if patch.GivenName != nil || patch.FamilyName != nil {
		name := card.Name()
		if name == nil {
			name = &vcard.Name{}
		}
		if patch.GivenName != nil {
			name.GivenName = strings.TrimSpace(*patch.GivenName)
		}
		if patch.FamilyName != nil {
			name.FamilyName = strings.TrimSpace(*patch.FamilyName)
		}
		card.SetName(name)
	}
	if patch.FullName != nil {
		card.SetValue(vcard.FieldFormattedName, strings.TrimSpace(*patch.FullName))
	} else if patch.GivenName != nil || patch.FamilyName != nil {
		name := card.Name()
		emails := card.Values(vcard.FieldEmail)
		phones := card.Values(vcard.FieldTelephone)
		if name != nil {
			card.SetValue(vcard.FieldFormattedName, contactDisplayName(name.GivenName, name.FamilyName, emails, phones))
		}
	}
	if patch.Emails != nil {
		setVCardValues(card, vcard.FieldEmail, *patch.Emails)
	}
	if patch.Phones != nil {
		setVCardValues(card, vcard.FieldTelephone, *patch.Phones)
	}
	if patch.Organization != nil {
		setOptionalVCardValue(card, vcard.FieldOrganization, *patch.Organization)
	}
	if patch.Title != nil {
		setOptionalVCardValue(card, vcard.FieldTitle, *patch.Title)
	}
	if patch.Note != nil {
		setOptionalVCardValue(card, vcard.FieldNote, *patch.Note)
	}
	if strings.TrimSpace(card.Value(vcard.FieldFormattedName)) == "" {
		return nil, fmt.Errorf("full name cannot be empty")
	}
	return card, nil
}

// DecodeVCard decodes a single vCard.
func DecodeVCard(data []byte) (vcard.Card, error) {
	card, err := vcard.NewDecoder(bytes.NewReader(data)).Decode()
	if err != nil {
		return nil, fmt.Errorf("failed to decode vCard: %w", err)
	}
	if card == nil || card.Value(vcard.FieldVersion) == "" {
		return nil, fmt.Errorf("failed to decode vCard: VERSION field missing")
	}
	return card, nil
}

// EncodeVCard encodes a vCard.
func EncodeVCard(card vcard.Card) ([]byte, error) {
	var buf bytes.Buffer
	if err := vcard.NewEncoder(&buf).Encode(card); err != nil {
		return nil, fmt.Errorf("failed to encode vCard: %w", err)
	}
	return buf.Bytes(), nil
}

func ensureVCardUID(card vcard.Card) (string, vcard.Card, error) {
	uid := strings.TrimSpace(card.Value(vcard.FieldUID))
	if uid == "" {
		uid = uuid.New().String()
		card.SetValue(vcard.FieldUID, uid)
	}
	if err := validateCalendarObjectUID(uid); err != nil {
		return "", nil, err
	}
	if strings.TrimSpace(card.Value(vcard.FieldFormattedName)) == "" {
		return "", nil, fmt.Errorf("vCard FN field is required")
	}
	return uid, card, nil
}
