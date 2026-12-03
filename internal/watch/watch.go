package watch

type Value[T any] struct {
	updates chan T
	add     chan chan T
	remove  chan chan T
	stop    chan struct{}
	done    chan struct{}
}

func New[T any]() *Value[T] {
	v := &Value[T]{
		updates: make(chan T),
		add:     make(chan chan T),
		remove:  make(chan chan T),
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
	}

	go func() {
		sources := make(map[chan T]bool)

		var current T
		var initialized bool

		defer close(v.done)

		for {
			select {
			case value := <-v.updates:
				current = value
				initialized = true

				for source := range sources {
					select {
					case <-source:
					default:
					}

					source <- current
				}

			case source := <-v.add:
				sources[source] = true

				if initialized {
					source <- current
				}

			case source := <-v.remove:
				if sources[source] {
					delete(sources, source)
					close(source)
				}

			case <-v.stop:
				for source := range sources {
					close(source)
				}

				return
			}
		}
	}()

	return v
}

func (v *Value[T]) Sink() chan<- T {
	sink := make(chan T)

	go func() {
		for {
			select {
			case value, ok := <-sink:
				if !ok {
					return
				}

				select {
				case v.updates <- value:
				case <-v.done:
					return
				}

			case <-v.done:
				return
			}
		}
	}()

	return sink
}

func (v *Value[T]) Source() (<-chan T, func()) {
	source := make(chan T, 1)

	select {
	case v.add <- source:
	case <-v.done:
		close(source)
	}

	return source, func() {
		select {
		case v.remove <- source:
		case <-v.done:
		}
	}
}

func (v *Value[T]) Close() {
	select {
	case v.stop <- struct{}{}:
	case <-v.done:
	}

	<-v.done
}