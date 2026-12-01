package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"

	chatters "StreamTTS/Chatters"
	commands "StreamTTS/Commands"
	ev "StreamTTS/EnvVariables"
	messagehandling "StreamTTS/MessageHandling"
	randomchatters "StreamTTS/RandomChatters"
	twichcomm "StreamTTS/TwichComm"
)

func Clear() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		log.Println("Failed to clear terminal:", err)
	}
}

var TerminationChan = make(chan interface{}, 1)

func main() {
	if configerr := ev.LoadConfig(); configerr != nil {
		panic(configerr.Error())
	}
	go RunHTTPServer()

	ev.Enviroment.MainDB = chatters.EstablishDBConnection()
	messagehandling.LoadFilter()
	var envErr = ev.ReadEnvVariables()
	if envErr != nil {
		log.Printf("Failed to load enviroment: %v", envErr.Error())
		return
	}

	// Setting up this app's API key
	if ev.Enviroment.AppAPIKey == "" {
		ev.RegenerateAPIKey()
	}

	var isUserTokenValid = twichcomm.AuthenticateApp() 
	// Waiting for auth 
	ev.Enviroment.UserToken = <- twichcomm.AuthKeyChan
	if !isUserTokenValid {
		ev.SetUserToken()
	}

	// Double-checking user token
	if !twichcomm.IsTokenValid() {
		panic("Token is somehow invalid")
	}

	// We are authenticated
	randomchatters.Init()
	messagehandling.InitActivityMeter()
	if err := commands.InitComands(); err != nil {
		fmt.Printf("Failed to init comands. Error message: %s\n", err.Error())
	}
	ev.Enviroment.MainDB = chatters.EstablishDBConnection()

	// Setting up broadcaster ID
	ev.Enviroment.BroadcasterId = twichcomm.GetChannelId(ev.Config.BroadcasterLogin)
	
	var SessionInfo, connectionErr = twichcomm.ConnectToWs(ev.Enviroment.TwichAPIKey)
	if connectionErr != nil {
		fmt.Println(connectionErr.Error())
		return
	}
	RegisterSubscriptions(SessionInfo)

	Clear()

	<- TerminationChan
}

func RunHTTPServer() {
	http.HandleFunc("/auth", twichcomm.AuthKeyHttpEndpoint) 
	http.HandleFunc("/api/reload/filters", messagehandling.ReloadBannedWordList) 
	http.HandleFunc("/api/reload/config", ev.RelaoadConfigEndpoint) 
	randomchatters.RegisterEndpoints()
	messagehandling.RegisterEndpoints()
	http.ListenAndServe(":3000", nil)
}

func RegisterSubscriptions(sessionInfo *twichcomm.ConnectionInfo) {
	twichcomm.ClearSubscriptions()
	twichcomm.SubscribeToChat(sessionInfo)
}
