package app

// Embed the IANA timezone database so time.LoadLocation never depends on the
// host zoneinfo files. Several Android builds ship tzdata only inside an APEX
// that the Go runtime's Android lookup paths cannot read, which made every
// prayer call fail with an unknown-timezone error on those devices.
import _ "time/tzdata"
