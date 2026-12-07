//go:build !production

package main

// singleInstanceEnabled stays off for dev builds so `wails3 dev` can restart
// the app while a manual instance is still running.
const singleInstanceEnabled = false
