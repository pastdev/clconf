package secret

// secconf encoding as specified in the following format:
//
//	base64(gpg(gzip(data)))
//
// Adapted from github.com/xordataexchange/crypt/encoding/secconf (MIT), but
// built on github.com/ProtonMail/go-crypto/openpgp because the deprecated
// golang.org/x/crypto/openpgp package is flagged as insecure (GO-2026-5932).

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/ProtonMail/go-crypto/openpgp"
)

func secconfDecode(data []byte, secretKeyring io.Reader) ([]byte, error) {
	decoder := base64.NewDecoder(base64.StdEncoding, bytes.NewBuffer(data))
	entityList, err := openpgp.ReadArmoredKeyRing(secretKeyring)
	if err != nil {
		return nil, fmt.Errorf("read keyring: %w", err)
	}
	md, err := openpgp.ReadMessage(decoder, entityList, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("read message: %w", err)
	}
	gzReader, err := gzip.NewReader(md.UnverifiedBody)
	if err != nil {
		return nil, fmt.Errorf("gzip reader: %w", err)
	}
	defer func() { _ = gzReader.Close() }()
	b, err := io.ReadAll(gzReader)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	return b, nil
}

// secconfEncode encrypts data with all public keys found in the supplied
// keyring.
func secconfEncode(data []byte, keyring io.Reader) ([]byte, error) {
	entityList, err := openpgp.ReadArmoredKeyRing(keyring)
	if err != nil {
		return nil, fmt.Errorf("read keyring: %w", err)
	}
	buffer := new(bytes.Buffer)
	encoder := base64.NewEncoder(base64.StdEncoding, buffer)
	pgpWriter, err := openpgp.Encrypt(encoder, entityList, nil, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}
	gzWriter := gzip.NewWriter(pgpWriter)
	if _, err := gzWriter.Write(data); err != nil {
		return nil, fmt.Errorf("gzip write: %w", err)
	}
	if err := gzWriter.Close(); err != nil {
		return nil, fmt.Errorf("gzip close: %w", err)
	}
	if err := pgpWriter.Close(); err != nil {
		return nil, fmt.Errorf("pgp close: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("base64 close: %w", err)
	}
	return buffer.Bytes(), nil
}
