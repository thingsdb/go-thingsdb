package thingsdb

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/vmihailenco/msgpack/v5"
)

// roomEvent is an event dedicated to the rooms API (Join/Leave/Emit/Delete)
type onSession struct {
	Scope   string
	Session []byte
}

func (s *onSession) DecodeMsgpack(dec *msgpack.Decoder) error {
	n, err := dec.DecodeArrayLen()
	if err != nil {
		return err
	}
	if n != 2 {
		return fmt.Errorf("expected [string, bytes] tuple of length 2, got %d", n)
	}
	if s.Scope, err = dec.DecodeString(); err != nil {
		return err
	}
	if s.Session, err = dec.DecodeBytes(); err != nil {
		return err
	}
	return nil
}

func saveSessions(sessions map[string][]byte, sessionFn string) error {
	dir := filepath.Dir(sessionFn)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	payload, err := msgpack.Marshal(sessions)
	if err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp(dir, "."+filepath.Base(sessionFn)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmpFile.Name()

	cleanup := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpName)
	}

	if _, err := tmpFile.Write(payload); err != nil {
		cleanup()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, sessionFn); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func loadSessions(sessionFn string) (map[string][]byte, error) {
	data, err := os.ReadFile(sessionFn)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string][]byte{}, nil
		}
		return nil, err
	}

	var sessions map[string][]byte
	if err := msgpack.Unmarshal(data, &sessions); err != nil {
		return nil, fmt.Errorf("invalid session file format: %w", err)
	}
	if sessions == nil {
		sessions = map[string][]byte{}
	}
	return sessions, nil
}

func loadOrInitSessions(sessionFn string) (map[string][]byte, error) {
	if _, err := os.Stat(sessionFn); err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		sessions := map[string][]byte{}
		if err := saveSessions(sessions, sessionFn); err != nil {
			return nil, err
		}
		return sessions, nil
	}
	return loadSessions(sessionFn)
}
