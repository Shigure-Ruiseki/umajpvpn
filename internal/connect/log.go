package connect

import "sync"

var logHandlerState struct {
	sync.RWMutex
	handler func(level, message string)
}

// SetLogHandler installs the callback used to publish VPN lifecycle diagnostics.
func SetLogHandler(handler func(level, message string)) {
	logHandlerState.Lock()
	logHandlerState.handler = handler
	logHandlerState.Unlock()
}

func logEvent(level, message string) {
	logHandlerState.RLock()
	handler := logHandlerState.handler
	logHandlerState.RUnlock()
	if handler != nil {
		handler(level, message)
	}
}
