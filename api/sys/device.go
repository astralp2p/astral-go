package sys

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// DeviceClass is the class of device the node's astrald build is made for, one of
// the Class constants. A reader takes any other value as ClassUnknown.
type DeviceClass struct {
	Class astral.String8
}

func (DeviceClass) ObjectType() string { return "mod.sys.device_class" }

func (o DeviceClass) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&o).WriteTo(w)
}

func (o *DeviceClass) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(o).ReadFrom(r)
}

func (o DeviceClass) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&o).MarshalJSON()
}

func (o *DeviceClass) UnmarshalJSON(b []byte) error {
	return astral.Objectify(o).UnmarshalJSON(b)
}

// DeviceOS is the operating system family of the device, as GOOS names it.
type DeviceOS struct {
	OS astral.String8
}

func (DeviceOS) ObjectType() string { return "mod.sys.device_os" }

func (o DeviceOS) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&o).WriteTo(w)
}

func (o *DeviceOS) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(o).ReadFrom(r)
}

func (o DeviceOS) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&o).MarshalJSON()
}

func (o *DeviceOS) UnmarshalJSON(b []byte) error {
	return astral.Objectify(o).UnmarshalJSON(b)
}

// DeviceArch is the CPU architecture of the device, as GOARCH names it.
type DeviceArch struct {
	Arch astral.String8
}

func (DeviceArch) ObjectType() string { return "mod.sys.device_arch" }

func (o DeviceArch) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&o).WriteTo(w)
}

func (o *DeviceArch) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(o).ReadFrom(r)
}

func (o DeviceArch) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&o).MarshalJSON()
}

func (o *DeviceArch) UnmarshalJSON(b []byte) error {
	return astral.Objectify(o).UnmarshalJSON(b)
}

// OSVersion is the operating system release of the device, as the system names it.
type OSVersion struct {
	Version astral.String8
}

func (OSVersion) ObjectType() string { return "mod.sys.os_version" }

func (o OSVersion) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&o).WriteTo(w)
}

func (o *OSVersion) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(o).ReadFrom(r)
}

func (o OSVersion) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&o).MarshalJSON()
}

func (o *OSVersion) UnmarshalJSON(b []byte) error {
	return astral.Objectify(o).UnmarshalJSON(b)
}

// Hardware is the processing capacity and the memory of the device.
type Hardware struct {
	CPUCores    astral.Uint16 // logical CPUs
	MemoryTotal astral.Uint64 // bytes; 0 is unknown
}

func (Hardware) ObjectType() string { return "mod.sys.hardware" }

func (o Hardware) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&o).WriteTo(w)
}

func (o *Hardware) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(o).ReadFrom(r)
}

func (o Hardware) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&o).MarshalJSON()
}

func (o *Hardware) UnmarshalJSON(b []byte) error {
	return astral.Objectify(o).UnmarshalJSON(b)
}

// PowerSource is where the device draws power, one of the Source constants. A reader
// takes any other value as SourceUnknown.
type PowerSource struct {
	Source astral.String8
}

func (PowerSource) ObjectType() string { return "mod.sys.power_source" }

func (o PowerSource) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&o).WriteTo(w)
}

func (o *PowerSource) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(o).ReadFrom(r)
}

func (o PowerSource) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&o).MarshalJSON()
}

func (o *PowerSource) UnmarshalJSON(b []byte) error {
	return astral.Objectify(o).UnmarshalJSON(b)
}

// Battery is the battery of the device. An offering without it describes a device
// without a battery.
type Battery struct {
	Level astral.Uint8   // percent, rounded down to a multiple of 5
	State astral.String8 // one of the Battery constants
}

func (Battery) ObjectType() string { return "mod.sys.battery" }

func (o Battery) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&o).WriteTo(w)
}

func (o *Battery) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(o).ReadFrom(r)
}

func (o Battery) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&o).MarshalJSON()
}

func (o *Battery) UnmarshalJSON(b []byte) error {
	return astral.Objectify(o).UnmarshalJSON(b)
}

// AstraldVersion is the astrald build the node runs.
type AstraldVersion struct {
	Version astral.String8
}

func (AstraldVersion) ObjectType() string { return "mod.sys.astrald_version" }

func (o AstraldVersion) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&o).WriteTo(w)
}

func (o *AstraldVersion) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(o).ReadFrom(r)
}

func (o AstraldVersion) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&o).MarshalJSON()
}

func (o *AstraldVersion) UnmarshalJSON(b []byte) error {
	return astral.Objectify(o).UnmarshalJSON(b)
}

func init() {
	astral.MustAdd(&DeviceClass{})
	astral.MustAdd(&DeviceOS{})
	astral.MustAdd(&DeviceArch{})
	astral.MustAdd(&OSVersion{})
	astral.MustAdd(&Hardware{})
	astral.MustAdd(&PowerSource{})
	astral.MustAdd(&Battery{})
	astral.MustAdd(&AstraldVersion{})
}
