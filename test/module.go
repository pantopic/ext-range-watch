package main

import (
	"strconv"

	"github.com/pantopic/ext-range-watch/sdk-go"
)

var rw *range_watch.RangeWatch
var rw2 *range_watch.RangeWatch

func init() {
	rw = range_watch.New(1, recv)
	rw2 = range_watch.New(2, recv)
}

func main() {}

func recv(notices []range_watch.Notice) {
	for _, notice := range notices {
		s := strconv.Itoa(int(notice.Val))
		for _, id := range notice.IDs {
			s += " " + string(id)
		}
		println(s)
	}
}

//export test_group_start
func test_group_start() {
	rw.GroupStart()
}

//export test_group_stop
func test_group_stop() {
	rw.GroupStop()
}

//export test_emit
func test_emit(val uint32) {
	rw.Queue(uint64(val), [][]byte{
		[]byte(`test-100`),
		[]byte(`test-200`),
		[]byte(`test-300`),
	})
	rw.Flush()
}

//export test_queue
func test_queue(val uint32) {
	rw.Queue(uint64(val), [][]byte{
		[]byte(`test-100`),
		[]byte(`test-200`),
		[]byte(`test-300`),
	})
}

//export test_flush
func test_flush() {
	rw.Flush()
}

//export test_clear
func test_clear() {
	rw.Clear()
}

//export test_create
func test_create(from, to uint32) {
	id := watchID(from, to)
	rw.OpenStart(id,
		[]byte(`test-`+strconv.Itoa(int(from))),
		[]byte(`test-`+strconv.Itoa(int(to))),
	)
}

//export test_reserve
func test_reserve(from, to uint32) {
	rw.Reserve(watchID(from, to))
}

//export test_open
func test_open(from, to uint32) {
	id := watchID(from, to)
	rw.Open(id,
		[]byte(`test-`+strconv.Itoa(int(from))),
		[]byte(`test-`+strconv.Itoa(int(to))),
	)
}

//export test_start
func test_start(from, to uint32) {
	id := watchID(from, to)
	rw.Start(id)
}

//export test_emit_2
func test_emit_2(val uint32) {
	rw.Queue(uint64(val), [][]byte{
		[]byte(`test-` + strconv.Itoa(int(val))),
	})
	rw.Flush()
}

//export test_stop
func test_stop(from, to uint32) {
	id := watchID(from, to)
	rw.Stop(id)
}

//export test_2_group_start
func test_2_group_start() {
	rw2.GroupStart()
}

//export test_2_create
func test_2_create(from, to uint32) {
	id := watchID(from, to)
	rw2.OpenStart(id,
		[]byte(`test-`+strconv.Itoa(int(from))),
		[]byte(`test-`+strconv.Itoa(int(to))),
	)
}

//export test_2_emit
func test_2_emit(val uint32) {
	rw2.Queue(uint64(val), [][]byte{
		[]byte(`test-100`),
		[]byte(`test-200`),
		[]byte(`test-300`),
	})
	rw2.Flush()
}

//export test_2_queue
func test_2_queue(val uint32) {
	rw2.Queue(uint64(val), [][]byte{
		[]byte(`test-100`),
		[]byte(`test-200`),
		[]byte(`test-300`),
	})
}

//export test_2_flush
func test_2_flush() {
	rw2.Flush()
}

//export test_2_clear
func test_2_clear() {
	rw2.Clear()
}

func watchID(from, to uint32) []byte {
	// ie. "100-200"
	return []byte(strconv.Itoa(int(from)) + `-` + strconv.Itoa(int(to)))
}

// Fix for lint rule `unusedfunc`
var _ = test_2_clear
var _ = test_2_create
var _ = test_2_emit
var _ = test_2_flush
var _ = test_2_group_start
var _ = test_2_queue
var _ = test_clear
var _ = test_create
var _ = test_emit
var _ = test_emit_2
var _ = test_flush
var _ = test_group_start
var _ = test_group_stop
var _ = test_open
var _ = test_queue
var _ = test_reserve
var _ = test_start
var _ = test_stop
