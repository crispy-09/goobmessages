package main

import (
	"errors"

	"goobmessages/internal/keychain"
	"goobmessages/internal/msgcache"
)

// The message cache key lives in the OS keyring (Secret Service "login" collection on Linux, Credential Manager on
// Windows), not next to the cache. Without it the cache stays off; unpairing deletes it, so leftover cache files
// (or copies of them, e.g. on an SSD or in a backup) can't be decrypted.
const (
	keyringUser = "message-cache-key"
)

// unlockMessageCache loads or creates the key and turns the cache on. Run it in a goroutine: if the keyring is locked
// the desktop shows its unlock prompt, and this waits for it. Until then chats simply load from the phone.
func (a *App) unlockMessageCache() {
	gen := a.msgCache.Generation()
	stored, err := keychain.Get(keyringUser)
	if err == nil {
		if key := stored; len(key) == msgcache.KeySize {
			a.setCacheKey(gen, key, false)
			return
		}
		a.log.Warn().Msg("Message cache key in the keyring is invalid, replacing it")
	} else if !errors.Is(err, keychain.ErrNotFound) {
		a.log.Warn().Err(err).Msg("Keyring unavailable, message cache is off")
		return
	}
	key := msgcache.NewKey()
	if err := keychain.Set(keyringUser, key); err != nil {
		a.log.Warn().Err(err).Msg("Couldn't save the message cache key to the keyring, message cache is off")
		return
	}
	a.setCacheKey(gen, key, true)
}

func (a *App) setCacheKey(gen uint64, key []byte, fresh bool) {
	// An unpair while the keyring prompt was open: that key is being deleted, don't use it.
	if a.msgCache.Generation() != gen {
		return
	}
	if err := a.msgCache.SetKey(key, fresh); err != nil {
		a.log.Warn().Err(err).Msg("Message cache key rejected")
		return
	}
	a.log.Info().Bool("new_key", fresh).Msg("Message cache unlocked")
	if a.hooks.Key != nil {
		a.hooks.Key(key, fresh) // the Send Later file is encrypted with it too
	}
}

// resetMessageCache deletes the cache and its key (unpairing), then sets up a new key for the next pairing.
func (a *App) resetMessageCache() {
	a.stopCacheSaves()
	if a.hooks.Key != nil {
		a.hooks.Key(nil, false)
	}
	a.msgCache.Clear()
	go func() {
		if err := keychain.Delete(keyringUser); err != nil && !errors.Is(err, keychain.ErrNotFound) {
			a.log.Warn().Err(err).Msg("Couldn't delete the message cache key")
		}
		a.unlockMessageCache()
	}()
}
