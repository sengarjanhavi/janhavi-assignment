package collector_registry

func RegisterScreenCollector() {
	NewRegistryBuilder().
		AddBuilder(NewCollectorBuilder().
			WithID("screen_data").
			WithName("Screen Information Collector").
			WithFields(
				"width",
				"height",
				"colorDepth",
				"pixelDepth",
				"availWidth",
				"availHeight",
				"orientation",
				"orientation.type",
				"orientation.angle",
			).
			WithCode(`(() => {
				const s = window.screen;
				const orientation = s.orientation || {};
				return {
					width: s.width,
					height: s.height,
					colorDepth: s.colorDepth,
					pixelDepth: s.pixelDepth,
					availWidth: s.availWidth,
					availHeight: s.availHeight,
					orientation: {
						type: orientation.type || null,
						angle: orientation.angle || 0
					}
				};
			})()`)).
		RegisterAll()
}
