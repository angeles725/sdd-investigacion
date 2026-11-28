package pdf

// scenarios is every scenario of the differential and of its replay, group by group.
func scenarios() []scenario {
	var all []scenario
	for _, g := range [][]scenario{usageScenarios(), fsScenarios(), routeScenarios(), engineScenarios(), rangeScenarios(), probeScenarios()} {
		all = append(all, g...)
	}
	return all
}
