module syncmkv

go 1.27.1

require github.com/gravity-zero/mkvgo v0.76.0

// The fork is v0.76.0 plus a fix that keeps TargetTypeValue in tags.
// Remove this line when upstream has the fix.
replace github.com/gravity-zero/mkvgo => github.com/IDisposable/mkvgo v0.76.1-0.20261214202951-f7b33132441a
