// Command orbit-academy is 星环学院 (Orbit Academy), a top-down arena survival game built with NSGo and game: a student of a magic academy walks through waves of monsters while weapons orbit them, levelling up the weapons, and racing rival students for the top of the leaderboard.
package main

import "github.com/nsgo-dev/nsgo"

func main() {
	nsgo.Run(Root,
		nsgo.WindowSize(Project.WindowSize()),
		nsgo.WindowMaximized(),
		nsgo.WindowConstraints(Project.WindowConstraints()),
		nsgo.Appearance(Project.Appearance()),
	)
}
