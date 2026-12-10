package terminal

const (
	Black         = "\033[30m"
	BlackBright   = "\033[90m"
	Blue          = "\033[34m"
	BlueBright    = "\033[94m"
	Cyan          = "\033[36m"
	CyanBright    = "\033[96m"
	Green         = "\033[32m"
	GreenBright   = "\033[92m"
	Magenta       = "\033[35m"
	MagentaBright = "\033[95m"
	Red           = "\033[31m"
	RedBright     = "\033[91m"
	White         = "\033[37m"
	WhiteBright   = "\033[97m"
	Yellow        = "\033[33m"
	YellowBright  = "\033[93m"

	Bold      = "\033[1m"
	Dim       = "\033[2m"
	Italic    = "\033[3m"
	Reset     = "\033[0m"
	Underline = "\033[4m"
)

var colors = map[string]string{
	"Black":         Black,
	"BlackBright":   BlackBright,
	"Blue":          Blue,
	"BlueBright":    BlueBright,
	"Cyan":          Cyan,
	"CyanBright":    CyanBright,
	"Green":         Green,
	"GreenBright":   GreenBright,
	"Magenta":       Magenta,
	"MagentaBright": MagentaBright,
	"Red":           Red,
	"RedBright":     RedBright,
	"White":         White,
	"WhiteBright":   WhiteBright,
	"Yellow":        Yellow,
	"YellowBright":  YellowBright,

	"Bold":      Bold,
	"Dim":       Dim,
	"Italic":    Italic,
	"Reset":     Reset,
	"Underline": Underline,
}
