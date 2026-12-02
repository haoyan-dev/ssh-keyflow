package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"ssh-keyflow/internal/state"
	"ssh-keyflow/internal/textout"
)

func newID(prefix string) (string, error) {
	identifier := make([]byte, 16)
	if _, err := rand.Read(identifier); err != nil {
		return "", err
	}
	return prefix + "-" + hex.EncodeToString(identifier), nil
}

func createKey(ctx context.Context, options Options, store *state.LockedStore, document *state.State, name string) (state.Key, error) {
	if len(document.Creations) > 0 {
		creation := document.Creations[0]
		return state.Key{}, textout.Refuse(fmt.Sprintf("unfinished creation %s at %s", creation.ID, creation.PrivatePath),
			"resume this saved operation before allocating another pair: ssh-keyflow resume --id "+creation.ID)
	}
	if strings.TrimSpace(name) == "" || strings.ContainsAny(name, "\x00\r\n") {
		return state.Key{}, fmt.Errorf("invalid management name")
	}
	keyID, err := newID("key")
	if err != nil {
		return state.Key{}, err
	}
	creationID, err := newID("creation")
	if err != nil {
		return state.Key{}, err
	}
	createdAt := time.Now().UTC()
	var safeName strings.Builder
	for _, character := range name {
		if safeName.Len() >= 48 {
			break
		}
		if unicode.IsLetter(character) || unicode.IsDigit(character) || character == '-' || character == '_' {
			safeName.WriteRune(character)
		} else {
			safeName.WriteByte('_')
		}
	}
	base := "id_ed25519_" + safeName.String() + "_" + createdAt.Format("20060102T150405Z")
	directory, err := filepath.Abs(filepath.Join(state.Directory(options.Home), "keys"))
	if err != nil {
		return state.Key{}, err
	}
	privatePath := ""
	for suffix := 0; ; suffix++ {
		filename := base
		if suffix > 0 {
			filename += fmt.Sprintf("_%d", suffix)
		}
		candidate := filepath.Join(directory, filename)
		occupied := false
		for _, path := range []string{candidate, candidate + ".pub"} {
			if _, err := os.Lstat(path); err == nil {
				occupied = true
			} else if !os.IsNotExist(err) {
				return state.Key{}, err
			}
		}
		for _, creation := range document.Creations {
			if creation.PrivatePath == candidate {
				occupied = true
			}
		}
		if !occupied {
			privatePath = candidate
			break
		}
	}
	plan := planText{summary: fmt.Sprintf("Create Ed25519 %q", name), sections: []textout.Section{{Title: "Key files", Lines: textout.Fields(
		textout.Field{Label: "Private", Value: privatePath},
		textout.Field{Label: "Public", Value: privatePath + ".pub"},
	)}}, closing: []string{"Enter passphrase in native ssh-keygen; an empty passphrase is allowed."}}
	if err := plan.write(options.Output); err != nil {
		return state.Key{}, err
	}
	answer, err := prompt(options, "Type yes to create:")
	if err != nil {
		return state.Key{}, err
	}
	if answer != "yes" {
		return state.Key{}, fmt.Errorf("cancelled; no changes made")
	}
	if err := integrity(*document); err != nil {
		return state.Key{}, err
	}
	for _, candidate := range []string{privatePath, privatePath + ".pub"} {
		if _, err := os.Lstat(candidate); err == nil {
			return state.Key{}, fmt.Errorf("requires review: creation path appeared during confirmation; preserved %s", candidate)
		} else if !os.IsNotExist(err) {
			return state.Key{}, err
		}
	}
	document.Creations = append(document.Creations, state.Creation{ID: creationID, KeyID: keyID, Name: name, PrivatePath: privatePath, PublicPath: privatePath + ".pub", CreatedAt: createdAt.Format(time.RFC3339Nano), Stage: "planned"})
	if err := store.Save(*document); err != nil {
		return state.Key{}, err
	}
	return finishCreation(ctx, options, store, document, len(document.Creations)-1)
}

func finishCreation(ctx context.Context, options Options, store *state.LockedStore, document *state.State, creationIndex int) (state.Key, error) {
	creation := &document.Creations[creationIndex]
	if err := integrity(*document); err != nil {
		return state.Key{}, err
	}
	if err := creationLocation(options.Home, *creation); err != nil {
		return state.Key{}, err
	}
	if err := observeCreation(creation); err != nil {
		return state.Key{}, err
	}
	creation.Stage = "pending"
	if err := store.Save(*document); err != nil {
		return state.Key{}, err
	}
	if creation.PrivateSHA256 == "" && creation.Fingerprint != "" {
		return state.Key{}, fmt.Errorf("requires review: public-only creation at %s; preserve it and restore the matching private file; no automatic deletion or generation", creation.PublicPath)
	}
	if creation.PrivateSHA256 == "" {
		generationErr := options.Runner.Run(ctx, Command{Name: "ssh-keygen", Args: []string{"-t", "ed25519", "-f", creation.PrivatePath}, Stdin: options.Input, Stdout: options.Output, Stderr: options.Output, Interactive: true})
		if err := observeCreation(creation); err != nil {
			return state.Key{}, err
		}
		if err := store.Save(*document); err != nil {
			return state.Key{}, err
		}
		if generationErr != nil {
			return state.Key{}, fmt.Errorf("creation interrupted; resume the recorded path: %w", generationErr)
		}
		if creation.PrivateSHA256 == "" {
			return state.Key{}, fmt.Errorf("creation interrupted; no private file; resume the recorded path")
		}
	}
	var derived bytes.Buffer
	if err := options.Runner.Run(ctx, Command{Name: "ssh-keygen", Args: []string{"-y", "-f", creation.PrivatePath}, Stdin: options.Input, Stdout: &derived, Stderr: options.Output, Interactive: true}); err != nil {
		return state.Key{}, err
	}
	derivedIdentity, err := fingerprint(derived.Bytes())
	if err != nil || !strings.HasPrefix(derived.String(), "ssh-ed25519 ") {
		return state.Key{}, fmt.Errorf("requires review: generated key is not Ed25519")
	}
	if err := observeCreation(creation); err != nil {
		return state.Key{}, err
	}
	if creation.Fingerprint != "" && creation.Fingerprint != derivedIdentity {
		return state.Key{}, fmt.Errorf("requires review: generated key pair mismatch")
	}
	if creation.Fingerprint == "" {
		publicFile, err := os.OpenFile(creation.PublicPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return state.Key{}, fmt.Errorf("preserve existing public file; requires review: %w", err)
		}
		_, writeErr := publicFile.Write(append(bytes.TrimSpace(derived.Bytes()), '\n'))
		syncErr := publicFile.Sync()
		closeErr := publicFile.Close()
		if writeErr != nil {
			return state.Key{}, writeErr
		}
		if syncErr != nil {
			return state.Key{}, syncErr
		}
		if closeErr != nil {
			return state.Key{}, closeErr
		}
	}
	if err := observeCreation(creation); err != nil {
		return state.Key{}, err
	}
	if err := integrity(*document); err != nil {
		return state.Key{}, err
	}
	key := state.Key{ID: creation.KeyID, Name: creation.Name, PublicPath: creation.PublicPath, PrivatePath: creation.PrivatePath, PrivateSHA256: creation.PrivateSHA256, Fingerprint: creation.Fingerprint, Origin: "created", CreatedAt: creation.CreatedAt}
	// The finished creation is replaced by its key in one atomic save.
	document.Creations = slices.Delete(document.Creations, creationIndex, creationIndex+1)
	document.Keys = append(document.Keys, key)
	if err := store.Save(*document); err != nil {
		return state.Key{}, err
	}
	_, err = fmt.Fprintln(options.Output, "Created", key.Name, key.Fingerprint)
	return key, err
}

func creationLocation(home string, creation state.Creation) error {
	directory, err := filepath.Abs(filepath.Join(state.Directory(home), "keys"))
	if err != nil {
		return err
	}
	if filepath.Dir(creation.PrivatePath) != directory || creation.PublicPath != creation.PrivatePath+".pub" || !strings.HasPrefix(filepath.Base(creation.PrivatePath), "id_ed25519_") {
		return fmt.Errorf("requires review: creation path outside managed keys")
	}
	return plainDirectory(directory)
}

// plainDirectory refuses a directory that is, or sits under, a link.
func plainDirectory(directory string) error {
	for current := directory; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("requires review: linked or invalid directory %s", current)
		}
		if filepath.Dir(current) == current {
			return nil
		}
	}
}

func observeCreation(creation *state.Creation) error {
	for _, path := range []string{creation.PrivatePath, creation.PublicPath} {
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			if (path == creation.PrivatePath && creation.PrivateSHA256 != "") || (path == creation.PublicPath && creation.Fingerprint != "") {
				return fmt.Errorf("requires review: recorded creation file missing %s", path)
			}
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("requires review: non-regular creation file %s", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if len(data) == 0 {
			return fmt.Errorf("requires review: empty creation file %s", path)
		}
		if path == creation.PrivatePath {
			digest := sha256.Sum256(data)
			actual := hex.EncodeToString(digest[:])
			if creation.PrivateSHA256 != "" && creation.PrivateSHA256 != actual {
				return fmt.Errorf("requires review: creation private file mismatch")
			}
			creation.PrivateSHA256 = actual
		} else {
			identity, err := fingerprint(data)
			if err != nil || (creation.Fingerprint != "" && identity != creation.Fingerprint) {
				return fmt.Errorf("requires review: creation public fingerprint mismatch")
			}
			creation.Fingerprint = identity
		}
	}
	return nil
}
