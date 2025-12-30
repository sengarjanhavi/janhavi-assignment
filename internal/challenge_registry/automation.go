package challenge_registry

func RegisterAutomationChallenges() {
	NewRegistryBuilder().
		AddBuilder(NewChallengeBuilder().
			WithID("navigator_webdriver").
			WithCategory(CategoryAutomation).
			WithName("Navigator WebDriver Detection").
			WithTags("selenium", "puppeteer", "playwright").
			WithCode(`(() => navigator.webdriver === true)()`)).
		AddBuilder(NewChallengeBuilder().
			WithID("phantom_check").
			WithCategory(CategoryAutomation).
			WithName("PhantomJS Detection").
			WithTags("phantomjs", "legacy").
			WithCode(`(() => {
				return window.callPhantom !== undefined ||
				       window._phantom !== undefined ||
				       window.phantom !== undefined;
			})()`)).
		AddBuilder(NewChallengeBuilder().
			WithID("nightmare_check").
			WithCategory(CategoryAutomation).
			WithName("Nightmare.js Detection").
			WithTags("nightmare", "electron").
			WithCode(`(() => window.__nightmare !== undefined)()`)).
		AddBuilder(NewChallengeBuilder().
			WithID("selenium_check").
			WithCategory(CategoryAutomation).
			WithName("Selenium Detection").
			WithTags("selenium", "webdriver").
			WithCode(`(() => {
				return window.document.$cdc_asdjflasutopfhvcZLmcfl_ !== undefined ||
				       window.document.__selenium_evaluate !== undefined ||
				       window.document.__webdriver_script_fn !== undefined;
			})()`)).
		RegisterAll()
}
