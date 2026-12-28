package lan

type certState int

const (
	certNone  certState = iota
	certValid           // öffentlich vertrauenswürdige Kette
	certExpired
)

type notice int

const (
	noticeGreen notice = iota
	noticeIssuing
	noticeRenewing
	noticeRebind
	noticeNoGreen // kein State oder keine LAN-IP
)

type statusInputs struct {
	cert        certState
	rebindOK    bool
	greenURL    string // "" ⇒ kein State oder keine LAN-IP
	fallbackURL string // "" ⇒ keine LAN-IP bekannt
}

type statusView struct {
	primaryURL string
	refresh    bool
	notice     notice
}

// decideStatus prüft Rebind zuerst: Blockiert der Router, ist die grüne Adresse trotz Zertifikat unerreichbar.
// Ohne State kein Refresh, denn er entsteht nur beim Start (Run); eine fehlende LAN-IP kommt mit dem WLAN.
func decideStatus(in statusInputs) statusView {
	switch {
	case in.greenURL == "":
		return statusView{primaryURL: in.fallbackURL, refresh: in.fallbackURL == "", notice: noticeNoGreen}
	case !in.rebindOK:
		return statusView{primaryURL: in.fallbackURL, refresh: true, notice: noticeRebind}
	case in.cert == certValid:
		return statusView{primaryURL: in.greenURL, notice: noticeGreen}
	case in.cert == certExpired:
		return statusView{primaryURL: in.fallbackURL, refresh: true, notice: noticeRenewing}
	default: // certNone
		return statusView{primaryURL: in.fallbackURL, refresh: true, notice: noticeIssuing}
	}
}
