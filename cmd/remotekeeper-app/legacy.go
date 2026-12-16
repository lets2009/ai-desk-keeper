package main

import "strings"

// legacyApp is an older name of this app. A copy left on the PC starts at logon
// next to this one (another single-instance ID) and fights over the same folders.
type legacyApp struct {
	exe      string // GUI executable
	runValue string // value name under HKCU\...\CurrentVersion\Run
}

var legacyApps = []legacyApp{
	{exe: "AIDeskKeeper.exe", runValue: "ai-desk-keeper"},
	{exe: "MachiukeAI.exe", runValue: "machiuke-ai"},
}

// legacyExe reports whether a process image name is an old copy of this app.
func legacyExe(name string) bool {
	for _, a := range legacyApps {
		if strings.EqualFold(name, a.exe) {
			return true
		}
	}
	return false
}
