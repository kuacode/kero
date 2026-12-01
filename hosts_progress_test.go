package main

import (
	"testing"

	"kero/internal/settings"
	"kero/locales"
)

// setProgress turns a fetched or uploaded byte count into a percent for
// the note under a host's header: a real percent once the response names
// a size, never past 100, and unmeasured (-1) before one does.
func TestSetProgress(t *testing.T) {
	a := testApp(t)
	h := a.local()

	a.setProgress(h, 45, 100)
	if h.progress != 45 {
		t.Errorf("45 of 100 reads %d%%, want 45", h.progress)
	}

	a.setProgress(h, 150, 100)
	if h.progress != 100 {
		t.Errorf("a count past the total clamps to %d, want 100", h.progress)
	}

	a.setProgress(h, 40, 0)
	if h.progress != -1 {
		t.Errorf("a fetch with no size yet reads %d, want -1", h.progress)
	}

	// A host that has gone away takes no figure.
	ghost := &host{name: "gone"}
	a.setProgress(ghost, 5, 10)
	if ghost.progress != 0 {
		t.Errorf("a host off the sidebar took a progress of %d", ghost.progress)
	}
}

// setStage names the leg of an update and the address a download comes
// from; the note reads the values until hostRequest's final update clears
// them in one pass alongside busy and the figure.
func TestProgressStage(t *testing.T) {
	a := testApp(t)
	h := a.local()
	a.setStage(h, "download", "https://gh-proxy.com/archive.tar.gz")
	if h.progressStage != "download" || h.progressURL != "https://gh-proxy.com/archive.tar.gz" {
		t.Errorf("setStage did not stick: stage=%q url=%q", h.progressStage, h.progressURL)
	}
	a.setProgress(h, 45, 100)
	if h.progressStage != "download" || h.progress != 45 {
		t.Errorf("setProgress disturbed the stage: stage=%q progress=%d", h.progressStage, h.progress)
	}
}

// The note under a host's installing or updating header reads the real
// percent once it is known, and that the work started before a size can
// be measured, rather than a misleading zero.
func TestHostProgressDetail(t *testing.T) {
	h := &host{name: "build"}
	h.progress = 45
	if got := hostProgressDetail(h); got != "45%" {
		t.Errorf("progress 45 reads %q, want \"45%%\"", got)
	}

	h.progress = -1
	if got := hostProgressDetail(h); got != locales.HostProgressStarting() {
		t.Errorf("no total reads %q, want %q", got, locales.HostProgressStarting())
	}

	// A download names the address it waits on, beside its figure.
	h.progressStage = "download"
	h.progressURL = "https://gh-proxy.com/archive.tar.gz"
	h.progress = 45
	if got := hostProgressDetail(h); got != locales.HostProgressDownload(h.progressURL, "45%") {
		t.Errorf("download detail reads %q, want the URL and percent", got)
	}
}

// The note's title names the leg in progress, so a download and an upload
// are told apart instead of both reading "Updating".
func TestHostBusyTitle(t *testing.T) {
	h := &host{name: "build", busy: "update", busyVersion: "2.1.36.4"}
	h.progressStage = "download"
	if got := hostBusyTitle(h); got != locales.HostUpdatingDownload(h.busyVersion) {
		t.Errorf("download title %q, want %q", got, locales.HostUpdatingDownload(h.busyVersion))
	}
	h.progressStage = "upload"
	if got := hostBusyTitle(h); got != locales.HostUpdatingUpload(h.busyVersion) {
		t.Errorf("upload title %q, want %q", got, locales.HostUpdatingUpload(h.busyVersion))
	}
	h.progressStage = ""
	if got := hostBusyTitle(h); got != locales.HostUpdating(h.name) {
		t.Errorf("plain update title %q, want %q", got, locales.HostUpdating(h.name))
	}

	// An install has the same two legs: the app downloads the archive, then
	// uploads it. Each stage names itself, so a stall says which leg waited.
	h.busy = "install"
	h.progressStage = "download"
	if got := hostBusyTitle(h); got != locales.HostInstallingDownload(h.busyVersion) {
		t.Errorf("install download title %q, want %q", got, locales.HostInstallingDownload(h.busyVersion))
	}
	h.progressStage = "upload"
	if got := hostBusyTitle(h); got != locales.HostInstallingUpload(h.busyVersion) {
		t.Errorf("install upload title %q, want %q", got, locales.HostInstallingUpload(h.busyVersion))
	}
	h.progressStage = ""
	if got := hostBusyTitle(h); got != locales.HostInstalling(h.name) {
		t.Errorf("plain install title %q, want %q", got, locales.HostInstalling(h.name))
	}
}

// "Download on this machine, then upload" is on by default, so a host
// that cannot reach its releases still installs.
func TestLocalDownloadDefault(t *testing.T) {
	a := testApp(t)
	if !settings.Default().LocalDownload {
		t.Error("local-download is off by default, want on")
	}
	if !a.set.LocalDownload {
		t.Error("the app's setting is off by default, want on")
	}
}
