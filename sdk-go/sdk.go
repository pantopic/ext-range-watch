package range_watch

type RangeWatch struct {
	id   uint64
	recv func(items []Notice)
}

// New creates a new range watch
func New(id uint64, fn func(items []Notice)) *RangeWatch {
	if _, exists := m[id]; exists {
		panic(ErrWatchAlreadyExists)
	}
	w := &RangeWatch{id, fn}
	m[id] = w
	return w
}

// Queue queues a value to be broadcast to watchers of a set of keys
func (rw *RangeWatch) Queue(v uint64, keys [][]byte) {
	_val = v
	_bufLen = 0
	for _, k := range keys {
		if !appendKey(k) {
			_queue(rw.id)
			_bufLen = 0
			appendKey(k)
		}
	}
	if _bufLen > 0 {
		_queue(rw.id)
	}
}

// Flush broadcasts queued alerts to watchers sequentially and asynchronously
func (rw *RangeWatch) Flush() error {
	_flush(rw.id)
	return getErr()
}

// Clear empties the broadcast queue
func (rw *RangeWatch) Clear() error {
	_clear(rw.id)
	return getErr()
}

// Reserve locks the range watch id for future opening
func (rw *RangeWatch) Reserve(id []byte) error {
	setData(id)
	_reserve(rw.id)
	return getErr()
}

// Open starts receiving values into a buffer
func (rw *RangeWatch) Open(id, from, to []byte) error {
	_bufLen = 0
	appendKey(id)
	appendKey(from)
	appendKey(to)
	_val = 0
	_open(rw.id)
	return getErr()
}

// OpenStart starts receiving and processing values in one step
func (rw *RangeWatch) OpenStart(id, from, to []byte) error {
	_bufLen = 0
	appendKey(id)
	appendKey(from)
	appendKey(to)
	_val = 1
	_open(rw.id)
	return getErr()
}

// Start begins the processing of values in the buffer
func (rw *RangeWatch) Start(id []byte) error {
	setData(id)
	_start(rw.id)
	return getErr()
}

// Stop closes the range watch
func (rw *RangeWatch) Stop(id []byte) error {
	setData(id)
	_stop(rw.id)
	return getErr()
}

// GroupStart starts the watch group
func (rw *RangeWatch) GroupStart() {
	_group_start(rw.id)
}

// GroupStop stops the watch group
func (rw *RangeWatch) GroupStop() {
	_group_stop(rw.id)
}
