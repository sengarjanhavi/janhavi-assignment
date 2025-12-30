package challenge_registry

func RegisterBrotectorChallenges() {
	NewRegistryBuilder().
		AddBuilder(NewChallengeBuilder().
			WithID("cdp_runtime_enable").
			WithCategory(CategoryAutomation).
			WithName("CDP Runtime Enable Detection").
			WithTags("cdp", "devtools").
			WithCode(`(() => {
				try {
					const err = new Error();
					Error.captureStackTrace(err);
					return err.stack.includes('Runtime.enable');
				} catch { return false; }
			})()`)).
		AddBuilder(NewChallengeBuilder().
			WithID("playwright_init").
			WithCategory(CategoryAutomation).
			WithName("Playwright Init Scripts Detection").
			WithTags("playwright").
			WithCode(`(() => {
				return window.__playwright !== undefined ||
				       window.__pwInitScripts !== undefined;
			})()`)).
		AddBuilder(NewChallengeBuilder().
			WithID("puppeteer_binding").
			WithCategory(CategoryAutomation).
			WithName("Puppeteer Binding Detection").
			WithTags("puppeteer").
			WithCode(`(() => {
				return window.__puppeteer_binding !== undefined;
			})()`)).
		AddBuilder(NewChallengeBuilder().
			WithID("chrome_headless").
			WithCategory(CategoryBrowser).
			WithName("Chrome Headless Detection").
			WithTags("headless", "chrome").
			WithCode(`(() => {
				return /HeadlessChrome/.test(navigator.userAgent) ||
				       navigator.webdriver === true;
			})()`)).
		RegisterAll()
}
