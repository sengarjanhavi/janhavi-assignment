package ids

type FieldID string

func (f FieldID) String() string { return string(f) }

/* Screen */

type ScreenFields struct{}

var Screen = ScreenFields{}

func (ScreenFields) Width() FieldID      { return "width" }
func (ScreenFields) Height() FieldID     { return "height" }
func (ScreenFields) ColorDepth() FieldID { return "colorDepth" }

func (ScreenFields) Orientation() ScreenOrientationFields {
	return ScreenOrientationFields{}
}

type ScreenOrientationFields struct{}

func (ScreenOrientationFields) Parent() FieldID { return "orientation" }
func (ScreenOrientationFields) Type() FieldID   { return "orientation.type" }
func (ScreenOrientationFields) Angle() FieldID  { return "orientation.angle" }

/* Navigator */

type NavigatorFields struct{}

var Navigator = NavigatorFields{}

func (NavigatorFields) UserAgent() FieldID { return "userAgent" }
func (NavigatorFields) Language() FieldID  { return "language" }

func (NavigatorFields) Plugins() NavigatorPluginsFields {
	return NavigatorPluginsFields{}
}

type NavigatorPluginsFields struct{}

func (NavigatorPluginsFields) Parent() FieldID { return "plugins" }
func (NavigatorPluginsFields) Name() FieldID   { return "name" }

/* Performance */

type PerformanceFields struct{}

var Performance = PerformanceFields{}

func (PerformanceFields) TimeOrigin() FieldID { return "timeOrigin" }

func (PerformanceFields) Timing() PerformanceTimingFields {
	return PerformanceTimingFields{}
}

type PerformanceTimingFields struct{}

func (PerformanceTimingFields) Parent() FieldID      { return "timing" }
func (PerformanceTimingFields) DomComplete() FieldID { return "timing.domComplete" }
