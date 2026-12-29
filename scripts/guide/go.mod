// A module of its own, so that no ./... from the root enters it: many probes
// fail on purpose.
module guide

go 1.27

require github.com/intx4/quint-gonnect v0.0.0

replace github.com/intx4/quint-gonnect => ../..
