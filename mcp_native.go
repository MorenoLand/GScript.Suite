//go:build !js

package main

import suiteapp "github.com/MorenoLand/GScript.Suite2/app"

func bridgeRequested() bool    { return suiteapp.RunStdioBridge() }
func startMCP(a *suiteapp.App) { a.StartMCP() }
func stopMCP(a *suiteapp.App)  { a.StopMCP() }
