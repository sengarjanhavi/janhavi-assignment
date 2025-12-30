package collector_registry

func RegisterNavigatorCollector() {
	NewRegistryBuilder().
		AddBuilder(NewCollectorBuilder().
			WithID("navigator_data").
			WithName("Navigator Information Collector").
			WithFields(
				"userAgent",
				"language",
				"languages",
				"platform",
				"cookieEnabled",
				"hardwareConcurrency",
				"deviceMemory",
				"maxTouchPoints",
				"webdriver",
				"plugins",      // array of plugin objects
				"plugins.name", // field within each plugin
				"plugins.description",
				"plugins.filename",
			).
			WithCode(`(() => {
				const n = navigator;
				const plugins = [];
				for (let i = 0; i < n.plugins.length && i < 10; i++) {
					plugins.push({
						name: n.plugins[i].name,
						description: n.plugins[i].description,
						filename: n.plugins[i].filename
					});
				}
				return {
					userAgent: n.userAgent,
					language: n.language,
					languages: Array.from(n.languages || []),
					platform: n.platform,
					cookieEnabled: n.cookieEnabled,
					hardwareConcurrency: n.hardwareConcurrency,
					deviceMemory: n.deviceMemory,
					maxTouchPoints: n.maxTouchPoints,
					webdriver: n.webdriver,
					plugins: plugins
				};
			})()`)).
		RegisterAll()
}
