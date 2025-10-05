package scan

type Observer interface {
	Update(msg string)
}

type Observable struct {
	observers []Observer
}

func (o *Observable) Register(obs Observer) {
	o.observers = append(o.observers, obs)
}

func (o *Observable) Notify(msg string) {
	for _, obs := range o.observers {
		obs.Update(msg)
	}
}
