// Package sys holds the wire types and op names of the sys protocol: the
// node's manager and its appointment, and the device facts of the sys service.
package sys

import "errors"

const ModuleName = "sys"

// Service is the native service whose offering carries the device facts.
const Service = ModuleName

const (
	MethodBattery         = "sys.battery"
	MethodDevice          = "sys.device"
	MethodRegisterManager = "sys.register_manager"
)

var ErrProtocolError = errors.New("protocol error")

// The values of DeviceClass.Class.
const (
	ClassMobile   = "mobile"
	ClassDesktop  = "desktop"
	ClassServer   = "server"
	ClassTV       = "tv"
	ClassEmbedded = "embedded"
	ClassUnknown  = "unknown"
)

// The values of PowerSource.Source.
const (
	SourceExternal = "external"
	SourceBattery  = "battery"
	SourceUnknown  = "unknown"
)

// The values of Battery.State.
const (
	BatteryCharging    = "charging"
	BatteryDischarging = "discharging"
	BatteryFull        = "full"
	BatteryNotCharging = "not_charging"
	BatteryUnknown     = "unknown"
)
