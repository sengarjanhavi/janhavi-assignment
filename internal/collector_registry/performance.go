package collector_registry

func RegisterPerformanceCollector() {
	NewRegistryBuilder().
		AddBuilder(NewCollectorBuilder().
			WithID("performance_data").
			WithName("Performance Timing Collector").
			WithFields(
				"timeOrigin",
				"timing",
				"timing.navigationStart",
				"timing.fetchStart",
				"timing.domainLookupStart",
				"timing.domainLookupEnd",
				"timing.connectStart",
				"timing.connectEnd",
				"timing.requestStart",
				"timing.responseStart",
				"timing.responseEnd",
				"timing.domLoading",
				"timing.domInteractive",
				"timing.domComplete",
				"timing.loadEventStart",
				"timing.loadEventEnd",
				"memory",
				"memory.jsHeapSizeLimit",
				"memory.totalJSHeapSize",
				"memory.usedJSHeapSize",
			).
			WithCode(`(() => {
				const p = performance;
				const t = p.timing || {};
				const m = p.memory || {};
				return {
					timeOrigin: p.timeOrigin,
					timing: {
						navigationStart: t.navigationStart,
						fetchStart: t.fetchStart,
						domainLookupStart: t.domainLookupStart,
						domainLookupEnd: t.domainLookupEnd,
						connectStart: t.connectStart,
						connectEnd: t.connectEnd,
						requestStart: t.requestStart,
						responseStart: t.responseStart,
						responseEnd: t.responseEnd,
						domLoading: t.domLoading,
						domInteractive: t.domInteractive,
						domComplete: t.domComplete,
						loadEventStart: t.loadEventStart,
						loadEventEnd: t.loadEventEnd
					},
					memory: {
						jsHeapSizeLimit: m.jsHeapSizeLimit,
						totalJSHeapSize: m.totalJSHeapSize,
						usedJSHeapSize: m.usedJSHeapSize
					}
				};
			})()`)).
		RegisterAll()
}
