package main

import (
	"goobmessages/internal/keychain"
	"goobmessages/internal/storage"
)

// keychainSession keeps the paired session in the login keychain (item "dev.goob.messages", account "session").
type keychainSession struct{}

func (keychainSession) Get() ([]byte, error) { return keychain.Get("session") }
func (keychainSession) Set(b []byte) error   { return keychain.Set("session", b) }
func (keychainSession) Delete() error        { return keychain.Delete("session") }

func useSystemSessionStore() { storage.UseSessionStore(keychainSession{}) }
