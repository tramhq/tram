// Package jobrun lets jobs pass a validated invocation through app to a queue.
package jobrun

// Run holds a durable job name and a record ID. Only Tram can create a nonzero Run.
type Run struct{ name, id string }

func New(name, id string) Run { return Run{name, id} }

// Values returns the queue name of the job and the exact decimal record ID.
func (r Run) Values() (string, string) { return r.name, r.id }
