package uax

func (p *Parser) matchCPU(tokens []token, out *Result) {
	for i := range tokens {
		if tokens[i].comment != "" {
			cpu := parseCPUFromComment(tokens[i].comment)
			if cpu.Architecture != "" {
				out.CPU = cpu
				return
			}
		}
	}
}

// cpuWords are matched case-insensitively; the first one in the list wins.
// parseCPUFromComment depends on the positions.
var cpuWords = newWordSet(
	"x86_64", "x86-64", "x64", "win64", "amd64", // 0-4
	"aarch64", "arm64", // 5-6
	"i686", "i386", "x86", // 7-9
	"arm",     // 10
	"android", // 11
)

func parseCPUFromComment(comment string) CPU {
	switch w := cpuWords.match(comment); {
	case w <= 4:
		return CPU{Architecture: "x86_64", Bits: 64}
	case w <= 6:
		return CPU{Architecture: "arm64", Bits: 64}
	case w <= 9:
		return CPU{Architecture: "x86", Bits: 32}
	case w == 10:
		return CPU{Architecture: "arm", Bits: 32}
	case w == 11:
		// Most Android devices are arm64 these days
		return CPU{Architecture: "arm64", Bits: 64}
	}
	return CPU{}
}
