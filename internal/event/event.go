package event

import "sync"

type ConfigChange struct {
	ApplicationName string
	ConfigName      string
	Type            string
	Value           string
	Deleted         bool
}

type Subscriber struct {
	ApplicationName string
	ConfigName      string
	Ch              chan ConfigChange
}

var subs sync.Map

func Subscribe(app, config string) *Subscriber {
	s := &Subscriber{
		ApplicationName: app,
		ConfigName:      config,
		Ch:              make(chan ConfigChange, 128),
	}
	subs.Store(s, struct{}{})
	return s
}

func Unsubscribe(s *Subscriber) {
	if s == nil {
		return
	}
	subs.Delete(s)
}

func Publish(change ConfigChange) {
	if change.ApplicationName == "" || change.ConfigName == "" {
		return
	}
	subs.Range(func(k, _ any) bool {
		s := k.(*Subscriber)
		if s.ApplicationName == change.ApplicationName && s.ConfigName == change.ConfigName {
			select {
			case s.Ch <- change:
			default:
			}
		}
		return true
	})
}

func PublishAppDeleted(appName string) {
	if appName == "" {
		return
	}
	subs.Range(func(k, _ any) bool {
		s := k.(*Subscriber)
		if s.ApplicationName == appName {
			select {
			case s.Ch <- ConfigChange{ApplicationName: appName, ConfigName: s.ConfigName, Deleted: true}:
			default:
			}
		}
		return true
	})
}
