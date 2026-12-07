# Switching from the Swift Goob Message app

GoobMessages does not read the Swift app's data, so nothing carries over by itself.

1. Pair again. Open GoobMessages, choose Sign in with Google, then confirm the emoji on the phone (Google Messages, Device pairing). The Swift app keeps its own pairing; both can be paired at once. Unpair the old one on the phone when you are done.
2. Allow notifications for GoobMessages when macOS asks (System Settings, Notifications). The new app has its own bundle id, `dev.goob.messages`, so earlier choices do not apply.
3. The first sign-in stores the session in the login keychain (item `dev.goob.messages`). macOS may ask once; choose Always Allow for the signed build.
4. Settings, Messages and General: set what you had before (Enter to send, previews, run in background, open at login). Pins and per-chat Hide Alerts start empty.
5. Drafts, Send Later items and blocked chats in the Swift app stay there. Blocked chats are kept by the phone (Spam and blocked), so they stay blocked.
6. Not yet in GoobMessages: recording voice messages (playing them works). The GoobLink call and phone-camera buttons are built but wait for commands GoobLink doesn't have yet.
7. Keep only one of the two apps open in the background to avoid double notifications.
