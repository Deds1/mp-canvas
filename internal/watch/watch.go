package watch

// Value is an abstraction over a shared variable of type T.
//
// The value changes once a send on any sink occurs, which in turn will cause
// a send to all sources.
//
// Note that the function names are from the client's point of view, not from
// the value's, so sink is a source for the value and and source is a sink.
type Value[T any] struct{}

// New creates a new value and starts the deamon resposible for handling the
// internals.
func New[T any]() *Value[T] {
	return nil
}

// Sink creates a new sink channel. Callers may freely pass this channel
// around and make send operations.
//
// Call [close] on the sink channel to signal that no more values will be sent
// through it.
func (c *Value[T]) Sink() (sink chan<- T)

// Source create a new source channel. Callers may freely pass this channel
// around, however, changes are reflected only once per channel, so each
// concurrent caller should have their own source.
//
// Call the returned close to signal that the channel will no longer be
// listened on.
func (c *Value[T]) Source() (source <-chan T, close func())

// Close terminates the value deamon, stops listening to sinks and closes all
// sources.
func (c *Value[T]) Close()
