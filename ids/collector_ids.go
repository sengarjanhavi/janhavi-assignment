package ids

type CollectorID string

func (c CollectorID) String() string { return string(c) }

const (
	CollectorScreen      CollectorID = "screen_data"
	CollectorNavigator   CollectorID = "navigator_data"
	CollectorPerformance CollectorID = "performance_data"
)

func AllCollectorIDs() []CollectorID {
	return []CollectorID{
		CollectorScreen,
		CollectorNavigator,
		CollectorPerformance,
	}
}
