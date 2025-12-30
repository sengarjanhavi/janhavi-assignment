package collector_registry

func RegisterAllCollectors() {
	RegisterScreenCollector()
	RegisterNavigatorCollector()
	RegisterPerformanceCollector()
}