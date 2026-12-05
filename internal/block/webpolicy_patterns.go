package block

func browserPatterns(sites []string) []string {
	patterns := make([]string, 0, len(sites)*2)
	for _, site := range sites {
		patterns = append(patterns, "*://"+site+"/*", "*://*."+site+"/*")
	}
	return patterns
}
