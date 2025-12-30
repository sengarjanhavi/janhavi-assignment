package ids

type ChallengeID string

func (c ChallengeID) String() string { return string(c) }

const (
	ChallengeNavigatorWebdriver ChallengeID = "navigator_webdriver"
	ChallengePhantomCheck       ChallengeID = "phantom_check"
	ChallengeNightmareCheck     ChallengeID = "nightmare_check"
	ChallengeSeleniumCheck      ChallengeID = "selenium_check"

	ChallengeCDPRuntimeEnable ChallengeID = "cdp_runtime_enable"
	ChallengePlaywrightInit   ChallengeID = "playwright_init"
	ChallengePuppeteerBinding ChallengeID = "puppeteer_binding"
	ChallengeChromeHeadless   ChallengeID = "chrome_headless"
)

func AllChallengeIDs() []ChallengeID {
	return []ChallengeID{
		ChallengeNavigatorWebdriver,
		ChallengePhantomCheck,
		ChallengeNightmareCheck,
		ChallengeSeleniumCheck,
		ChallengeCDPRuntimeEnable,
		ChallengePlaywrightInit,
		ChallengePuppeteerBinding,
		ChallengeChromeHeadless,
	}
}
