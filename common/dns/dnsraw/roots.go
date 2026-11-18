package dnsraw

import (
	"net"
)

type RootServerAddress struct {
	IPv4 net.IP
	IPv6 net.IP
}

var rootServers = []RootServerAddress{
	{IPv4: net.IPv4(198, 41, 0, 4), IPv6: net.ParseIP("2001:503:ba3e::2:30")},   // a.root-servers.net
	{IPv4: net.IPv4(199, 9, 14, 201), IPv6: net.ParseIP("2001:500:200::b")},     // b.root-servers.net
	{IPv4: net.IPv4(192, 33, 4, 12), IPv6: net.ParseIP("2001:500:2::c")},        // c.root-servers.net
	{IPv4: net.IPv4(199, 7, 91, 13), IPv6: net.ParseIP("2001:500:2d::d")},       // d.root-servers.net
	{IPv4: net.IPv4(192, 203, 230, 10), IPv6: net.ParseIP("2001:500:a8::e")},    // e.root-servers.net
	{IPv4: net.IPv4(192, 5, 5, 241), IPv6: net.ParseIP("2001:500:2f::f")},       // f.root-servers.net
	{IPv4: net.IPv4(192, 112, 36, 4), IPv6: net.ParseIP("2001:500:12::d0")},     // g.root-servers.net
	{IPv4: net.IPv4(198, 97, 190, 53), IPv6: net.ParseIP("2001:500:1::53")},     // h.root-servers.net
	{IPv4: net.IPv4(192, 36, 148, 17), IPv6: net.ParseIP("2001:7fe::53")},       // i.root-servers.net
	{IPv4: net.IPv4(192, 58, 128, 30), IPv6: net.ParseIP("2001:503:c27::2:30")}, // j.root-servers.net
	{IPv4: net.IPv4(193, 0, 14, 129), IPv6: net.ParseIP("2001:7fd::1")},         // k.root-servers.net
	{IPv4: net.IPv4(199, 7, 83, 42), IPv6: net.ParseIP("2001:500:9f::42")},      // l.root-servers.net
	{IPv4: net.IPv4(202, 12, 27, 33), IPv6: net.ParseIP("2001:dc3::35")},        // m.root-servers.net
}
