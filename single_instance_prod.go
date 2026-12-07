//go:build production

package main

// singleInstanceEnabled is on for release builds: a second launch focuses the
// window that is already running instead of dying on a busy port.
const singleInstanceEnabled = true
