package auth

import (
	"bytes"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/cogikyo/hgmx/pg"
)

type binding struct {
	Email      string              `json:"email"`
	RP         string              `json:"rp"`
	Handle     []byte              `json:"handle"`
	Credential webauthn.Credential `json:"credential"`
}

func (b binding) valid() bool {
	c := b.Credential
	if len(b.Handle) != 16 || len(c.ID) == 0 {
		return false
	}
	raw := protocol.AuthenticatorAttestationResponse{
		AuthenticatorResponse: protocol.AuthenticatorResponse{ClientDataJSON: c.Attestation.ClientDataJSON},
		AttestationObject:     c.Attestation.Object,
	}
	p, err := raw.Parse()
	if err != nil {
		return false
	}
	data := p.AttestationObject.AuthData
	if data.Verify(hash(b.RP), nil, true, true) != nil || !bytes.Equal(data.AttData.CredentialID, c.ID) || !bytes.Equal(data.AttData.CredentialPublicKey, c.PublicKey) {
		return false
	}
	_, err = webauthncose.ParsePublicKey(c.PublicKey)
	return err == nil
}

func (b binding) fingerprint() string {
	digest := hash(fmt.Sprintf("%s\x00%s\x00%x\x00%x\x00%x", b.Email, b.RP, b.Handle, b.Credential.ID, b.Credential.PublicKey))
	return hex.EncodeToString(digest[:16])
}

func bindingCommand(db *gorm.DB, verb, email, rp string, in io.Reader, out io.Writer) error {
	db = db.Session(&gorm.Session{Logger: logger.Discard})
	if verb == "check" {
		state, err := checkBinding(db, email, rp)
		if err != nil {
			return errors.New("auth: could not check shared passkey")
		}
		return json.MarshalWrite(out, state)
	}
	const limit = 128 << 10
	raw, err := io.ReadAll(io.LimitReader(in, limit+1))
	var b binding
	if err != nil || len(raw) > limit || json.Unmarshal(raw, &b, json.RejectUnknownMembers(true)) != nil || b.Email != email || b.RP != rp || !b.valid() {
		return errors.New("auth: invalid shared passkey record for this owner and relying party")
	}
	err = db.Transaction(func(tx *gorm.DB) error { return b.apply(tx, verb) })
	switch {
	case errors.Is(err, errKeyExists), errors.Is(err, pg.ErrDuplicate), errors.Is(err, pg.ErrNotFound):
		return errors.New("auth: no matching binding or conflict with an existing account or credential")
	case err != nil:
		return errors.New("auth: could not update shared passkey")
	}
	return nil
}

func (b binding) apply(tx *gorm.DB, verb string) error {
	if err := lock(tx, b.Email); err != nil {
		return err
	}
	if err := lock(tx, "shared:"+encodeID(b.Handle)); err != nil {
		return err
	}
	var u User
	err := tx.Raw("SELECT "+userColumns+" FROM auth_users WHERE email = ? FOR NO KEY UPDATE", b.Email).Take(&u).Error
	if errors.Is(err, pg.ErrNotFound) && verb == "bind" {
		u, err = createUser(tx, b.Email)
	}
	if err != nil {
		return err
	}
	c := b.Credential
	var keys []passkey
	if err := tx.Where("id = ? OR shared_handle = ? OR (user_id = ? AND shared_handle IS NOT NULL)", c.ID, b.Handle, u.ID).Limit(2).Find(&keys).Error; err != nil {
		return err
	}
	if len(keys) == 0 && verb == "bind" {
		var local bool
		if err := tx.Raw("SELECT EXISTS (SELECT 1 FROM auth_users WHERE handle = ?)", b.Handle).Scan(&local).Error; err != nil {
			return err
		}
		if local {
			return errKeyExists
		}
		return tx.Create(&passkey{
			ID: c.ID, UserID: u.ID, Name: "Shared passkey", Credential: pg.JSON[webauthn.Credential]{V: c},
			Created: time.Now(), SharedHandle: b.Handle,
		}).Error
	}
	if len(keys) == 0 {
		return pg.ErrNotFound
	}
	k := keys[0]
	if len(keys) != 1 || k.UserID != u.ID || !bytes.Equal(k.ID, c.ID) || !bytes.Equal(k.SharedHandle, b.Handle) ||
		!bytes.Equal(k.Credential.V.ID, c.ID) || !bytes.Equal(k.Credential.V.PublicKey, c.PublicKey) || !compatible(k.Credential.V, b.RP) {
		return errKeyExists
	}
	if verb == "bind" {
		return nil
	}
	res := tx.Delete(&passkey{}, "id = ? AND user_id = ? AND shared_handle = ?", c.ID, u.ID, b.Handle)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return pg.ErrNotFound
	}
	if err := tx.Exec(flowsOf, u.ID).Error; err != nil {
		return err
	}
	return tx.Exec("DELETE FROM auth_sessions WHERE user_id = ?", u.ID).Error
}

type bindingState struct {
	State       string     `json:"state"`
	Fingerprint string     `json:"fingerprint,omitempty"`
	Used        *time.Time `json:"used,omitempty"`
}

func checkBinding(db *gorm.DB, email, rp string) (bindingState, error) {
	var keys []struct {
		ID         []byte
		Handle     []byte
		Shared     bool
		Active     bool
		Credential pg.JSON[webauthn.Credential]
		Used       *time.Time
	}
	err := db.Raw(`
SELECT k.id, k.credential, k.used, coalesce(k.shared_handle, u.handle) AS handle, k.shared_handle IS NOT NULL AS shared,
	k.id IS NULL AND (
		EXISTS (SELECT FROM auth_sessions WHERE user_id = u.id) OR
		EXISTS (SELECT FROM auth_grants WHERE user_id = u.id) OR
		EXISTS (SELECT FROM auth_identities WHERE user_id = u.id) OR
		EXISTS (SELECT FROM auth_ceremonies WHERE user_id = u.id)
	) AS active
FROM auth_users u LEFT JOIN auth_passkeys k ON k.user_id = u.id
WHERE u.email = ? ORDER BY shared DESC LIMIT 2`, email).Scan(&keys).Error
	switch {
	case err != nil:
		return bindingState{}, err
	case len(keys) == 0:
		return bindingState{State: "keyless"}, nil
	case keys[0].Active:
		return bindingState{State: "active"}, nil
	case keys[0].ID == nil:
		return bindingState{State: "keyless"}, nil
	case len(keys) > 1 && keys[1].Shared:
		return bindingState{}, errKeyExists
	}
	k := keys[0]
	state := "local"
	switch {
	case k.Shared && len(keys) > 1:
		state = "mixed"
	case k.Shared:
		state = "shared"
	case len(keys) > 1 || !compatible(k.Credential.V, rp):
		return bindingState{State: state}, nil
	}
	b := binding{Email: email, RP: rp, Handle: k.Handle, Credential: k.Credential.V}
	if !bytes.Equal(k.ID, b.Credential.ID) || !b.valid() {
		return bindingState{}, errUnverified
	}
	return bindingState{State: state, Fingerprint: b.fingerprint(), Used: k.Used}, nil
}
