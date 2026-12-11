const std = @import("std");
const range_watch = @import("range_watch");

var arena_state = std.heap.ArenaAllocator.init(std.heap.wasm_allocator);
var rw: range_watch.RangeWatch = undefined;
var rw2: range_watch.RangeWatch = undefined;

export fn _start() void {
    range_watch.init(arena_state.allocator());
    rw = range_watch.RangeWatch.new(1, recv) catch unreachable;
    rw2 = range_watch.RangeWatch.new(2, recv) catch unreachable;
}

fn recv(notices: []range_watch.Notice) void {
    var tmp: [512]u8 = undefined;
    for (notices) |notice| {
        var offset: usize = 0;
        var written = std.fmt.bufPrint(tmp[offset..], "{d} ", .{notice.val}) catch return;
        offset += written.len;
        for (notice.ids, 0..) |id, index| {
            if (index > 0) {
                tmp[offset] = ' ';
                offset += 1;
            }
            written = std.fmt.bufPrint(tmp[offset..], "{s}", .{id}) catch return;
            offset += written.len;
        }
        tmp[offset] = '\n';
        offset += 1;
        const line = tmp[0..offset];
        const iovs = [_]std.os.wasi.ciovec_t{.{ .base = line.ptr, .len = line.len }};
        var nwritten: usize = undefined;
        _ = std.os.wasi.fd_write(1, &iovs, iovs.len, &nwritten);
    }
}

export fn test_group_start() void {
    rw.groupStart();
}

export fn test_group_stop() void {
    rw.groupStop();
}

export fn test_emit(val: u32) void {
    rw.queue(val, &.{
        "test-100",
        "test-200",
        "test-300",
    });
    rw.flush() catch unreachable;
}

export fn test_queue(val: u32) void {
    rw.queue(val, &.{
        "test-100",
        "test-200",
        "test-300",
    });
}

export fn test_flush() void {
    rw.flush() catch unreachable;
}

export fn test_clear() void {
    rw.clear() catch unreachable;
}

export fn test_create(from: u32, to: u32) void {
    var idb: [32]u8 = undefined;
    var fb: [32]u8 = undefined;
    var tb: [32]u8 = undefined;
    const id = watchID(&idb, from, to);
    rw.openStart(id, key(&fb, from), key(&tb, to)) catch {};
}

export fn test_reserve(from: u32, to: u32) void {
    var idb: [32]u8 = undefined;
    rw.reserve(watchID(&idb, from, to)) catch {};
}

export fn test_open(from: u32, to: u32) void {
    var idb: [32]u8 = undefined;
    var fb: [32]u8 = undefined;
    var tb: [32]u8 = undefined;
    const id = watchID(&idb, from, to);
    rw.open(id, key(&fb, from), key(&tb, to)) catch {};
}

export fn test_start(from: u32, to: u32) void {
    var idb: [32]u8 = undefined;
    rw.start(watchID(&idb, from, to)) catch {};
}

export fn test_emit_2(val: u32) void {
    var kb: [32]u8 = undefined;
    rw.queue(val, &.{key(&kb, val)});
    rw.flush() catch unreachable;
}

export fn test_stop(from: u32, to: u32) void {
    var idb: [32]u8 = undefined;
    rw.stop(watchID(&idb, from, to)) catch {};
}

export fn test_2_group_start() void {
    rw2.groupStart();
}

export fn test_2_group_stop() void {
    rw2.groupStop();
}

export fn test_2_emit(val: u32) void {
    rw2.queue(val, &.{
        "test-100",
        "test-200",
        "test-300",
    });
    rw2.flush() catch unreachable;
}

export fn test_2_queue(val: u32) void {
    rw2.queue(val, &.{
        "test-100",
        "test-200",
        "test-300",
    });
}

export fn test_2_flush() void {
    rw2.flush() catch unreachable;
}

export fn test_2_clear() void {
    rw2.clear() catch unreachable;
}

export fn test_2_create(from: u32, to: u32) void {
    var idb: [32]u8 = undefined;
    var fb: [32]u8 = undefined;
    var tb: [32]u8 = undefined;
    const id = watchID(&idb, from, to);
    rw2.openStart(id, key(&fb, from), key(&tb, to)) catch {};
}

// ie. "100-200"
fn watchID(buf: []u8, from: u32, to: u32) []const u8 {
    return std.fmt.bufPrint(buf, "{d}-{d}", .{ from, to }) catch unreachable;
}

// ie. "test-100"
fn key(buf: []u8, n: u32) []const u8 {
    return std.fmt.bufPrint(buf, "test-{d}", .{n}) catch unreachable;
}
