package main

import (
	"net/netip"
	"strings"

	"github.com/miekg/dns"
)

// TTLs in Sekunden. Die IP steckt im Namen, das Mapping ist also unveränderlich: Dank der langen
// A-TTL überstehen Geräte, die den Namen schon aufgelöst haben, einen Internet-Ausfall beim Fest.
const (
	ttlA        = 86400
	ttlDefault  = 3600
	ttlNegative = 300
)

// zoneConfig: alle Namen sind kanonisch (kleingeschrieben, mit Punkt am Ende).
type zoneConfig struct {
	zone     string
	authZone string // acme-dns-Zone, wird weitergeleitet
	nsName   string
	nsIP     netip.Addr // öffentliche IPv4 des VPS
}

type answerKind int

const (
	kindRefused answerKind = iota // Name außerhalb der eigenen Zonen
	kindForward
	kindA
	kindCNAME
	kindSOA
	kindNS
	kindNoData // Name existiert, hat aber keinen Record des gefragten Typs
	kindNXDomain
)

type answer struct {
	kind  answerKind
	ip    netip.Addr // gesetzt für kindA
	cname string     // gesetzt für kindCNAME (kanonisches Ziel)
	ttl   uint32     // gesetzt für kindA und kindCNAME
}

// resolve beantwortet `<lan-ip-mit-bindestrichen>.<install-id>.<zone>` rein rechnerisch. Die Install-ID ist
// die bei acme-dns registrierte Subdomain, deshalb ist auch der Challenge-CNAME berechenbar.
func resolve(cfg zoneConfig, qname string, qtype uint16) answer {
	name := dns.CanonicalName(qname)

	// Nur zur Diagnose: Der reguläre A-Record liegt beim DNS-Hoster der Elternzone.
	if name == cfg.nsName && qtype == dns.TypeA {
		return answer{kind: kindA, ip: cfg.nsIP, ttl: ttlDefault}
	}

	if name == cfg.authZone || strings.HasSuffix(name, "."+cfg.authZone) {
		return answer{kind: kindForward}
	}

	if name == cfg.zone {
		return apexAnswer(qtype)
	}
	if !strings.HasSuffix(name, "."+cfg.zone) {
		return answer{kind: kindRefused}
	}

	labels := strings.Split(strings.TrimSuffix(name, "."+cfg.zone), ".")
	// `<install-id>.<zone>` ist ein Empty Non-Terminal: NODATA statt NXDOMAIN, sonst dürfte ein Resolver mit
	// QNAME-Minimisation (RFC 7816/9156) die Auflösung der Kindnamen verweigern (RFC 8020).
	if len(labels) == 1 {
		return answer{kind: kindNoData}
	}
	if len(labels) != 2 {
		return answer{kind: kindNXDomain}
	}

	// Ein CNAME gilt für jeden Anfrage-Typ, daher keine qtype-Prüfung.
	if labels[0] == "_acme-challenge" {
		return answer{kind: kindCNAME, cname: labels[1] + "." + cfg.authZone, ttl: ttlDefault}
	}

	ip, ok := parseDashedIPv4(labels[0])
	if !ok {
		return answer{kind: kindNXDomain}
	}
	if qtype != dns.TypeA {
		return answer{kind: kindNoData}
	}
	return answer{kind: kindA, ip: ip, ttl: ttlA}
}

func apexAnswer(qtype uint16) answer {
	switch qtype {
	case dns.TypeSOA:
		return answer{kind: kindSOA}
	case dns.TypeNS:
		return answer{kind: kindNS}
	default:
		return answer{kind: kindNoData}
	}
}

// cgnat ist der Shared Address Space (RFC 6598), den manche Router im LAN vergeben.
var cgnat = netip.MustParsePrefix("100.64.0.0/10")

// parseDashedIPv4 nimmt nur LAN-Adressen an: Eine öffentliche IP hinter einem Wildcard-Zertifikat unter
// jotti.rocks wäre ein Phishing-Host mit gültigem TLS. Nicht-kanonische Labels lehnt netip.ParseAddr ab.
func parseDashedIPv4(label string) (netip.Addr, bool) {
	ip, err := netip.ParseAddr(strings.ReplaceAll(label, "-", "."))
	if err != nil || !ip.Is4() {
		return netip.Addr{}, false
	}
	if !ip.IsPrivate() && !ip.IsLinkLocalUnicast() && !ip.IsLoopback() && !cgnat.Contains(ip) {
		return netip.Addr{}, false
	}
	return ip, true
}

func buildResponse(cfg zoneConfig, req *dns.Msg, ans answer) *dns.Msg {
	msg := new(dns.Msg)
	msg.SetReply(req)
	msg.Authoritative = true

	q := req.Question[0]
	header := func(rrtype uint16, ttl uint32) dns.RR_Header {
		return dns.RR_Header{Name: q.Name, Rrtype: rrtype, Class: dns.ClassINET, Ttl: ttl}
	}

	switch ans.kind {
	case kindA:
		msg.Answer = []dns.RR{&dns.A{Hdr: header(dns.TypeA, ans.ttl), A: ans.ip.AsSlice()}}
	case kindCNAME:
		msg.Answer = []dns.RR{&dns.CNAME{Hdr: header(dns.TypeCNAME, ans.ttl), Target: ans.cname}}
	case kindSOA:
		msg.Answer = []dns.RR{soaRecord(cfg, ttlDefault)}
	case kindNS:
		msg.Answer = []dns.RR{&dns.NS{Hdr: header(dns.TypeNS, ttlDefault), Ns: cfg.nsName}}
	case kindNoData:
		msg.Ns = []dns.RR{soaRecord(cfg, ttlNegative)}
	case kindNXDomain:
		msg.Rcode = dns.RcodeNameError
		msg.Ns = []dns.RR{soaRecord(cfg, ttlNegative)}
	case kindRefused:
		msg.Rcode = dns.RcodeRefused
		msg.Authoritative = false
	case kindForward:
		fallthrough
	default:
		// ServeDNS leitet kindForward vor buildResponse weiter.
		panic("buildResponse: unbehandelter answerKind")
	}
	return msg
}

// soaRecord: Die Serial ist konstant, weil die Zone keine Zonentransfers kennt.
func soaRecord(cfg zoneConfig, ttl uint32) *dns.SOA {
	return &dns.SOA{
		Hdr:     dns.RR_Header{Name: cfg.zone, Rrtype: dns.TypeSOA, Class: dns.ClassINET, Ttl: ttl},
		Ns:      cfg.nsName,
		Mbox:    "hostmaster." + cfg.zone,
		Serial:  1,
		Refresh: 7200,
		Retry:   3600,
		Expire:  1209600,
		Minttl:  ttlNegative,
	}
}
