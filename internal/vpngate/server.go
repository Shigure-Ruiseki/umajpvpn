package vpngate

// Server contains lightweight relay metadata. OpenVPN configs are fetched
// separately for the selected relay instead of being retained for every row.
type Server struct {
	HostName     string
	IP           string
	Ping         int
	Speed        int
	CountryLong  string
	CountryShort string
	Sessions     int
	Operator     string
	Message      string
}
