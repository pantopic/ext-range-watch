const std = @import("std");
const abi = @import("abi.zig");

pub const Notice = abi.Notice;

pub const Error = error{
    WatchAlreadyExists,
    Host,
};

/// Registers an allocator
pub fn init(allocator: std.mem.Allocator) void {
    abi._allocator = allocator;
}

pub const RangeWatch = struct {
    id: u64,

    pub fn new(id: u64, recv: *const fn (notices: []Notice) void) Error!RangeWatch {
        if (abi._watches.contains(id)) return Error.WatchAlreadyExists;
        abi._watches.put(abi._allocator, id, recv) catch unreachable;
        return .{ .id = id };
    }

    /// Queues a value to be broadcast to watchers of a set of keys
    pub fn queue(rw: RangeWatch, v: u64, keys: []const []const u8) void {
        abi._val = v;
        abi._buf_len = 0;
        for (keys) |k| {
            if (!abi.appendKey(k)) {
                abi.__range_watch_queue(rw.id);
                abi._buf_len = 0;
                _ = abi.appendKey(k);
            }
        }
        if (abi._buf_len > 0) {
            abi.__range_watch_queue(rw.id);
        }
    }

    /// Broadcasts queued alerts
    pub fn flush(rw: RangeWatch) Error!void {
        abi.__range_watch_flush(rw.id);
        return abi.getErr();
    }

    /// Clears alert queue
    pub fn clear(rw: RangeWatch) Error!void {
        abi.__range_watch_clear(rw.id);
        return abi.getErr();
    }

    /// Locks the range watch id for future opening
    pub fn reserve(rw: RangeWatch, id: []const u8) Error!void {
        abi.setData(id);
        abi.__range_watch_reserve(rw.id);
        return abi.getErr();
    }

    /// Starts receiving values into a buffer
    pub fn open(rw: RangeWatch, id: []const u8, from: []const u8, to: []const u8) Error!void {
        abi._buf_len = 0;
        _ = abi.appendKey(id);
        _ = abi.appendKey(from);
        _ = abi.appendKey(to);
        abi._val = 0;
        abi.__range_watch_open(rw.id);
        return abi.getErr();
    }

    /// Starts receiving and processing values in one step
    pub fn openStart(rw: RangeWatch, id: []const u8, from: []const u8, to: []const u8) Error!void {
        abi._buf_len = 0;
        _ = abi.appendKey(id);
        _ = abi.appendKey(from);
        _ = abi.appendKey(to);
        abi._val = 1;
        abi.__range_watch_open(rw.id);
        return abi.getErr();
    }

    /// Begins the processing of values in the buffer
    pub fn start(rw: RangeWatch, id: []const u8) Error!void {
        abi.setData(id);
        abi.__range_watch_start(rw.id);
        return abi.getErr();
    }

    /// Closes the range watch
    pub fn stop(rw: RangeWatch, id: []const u8) Error!void {
        abi.setData(id);
        abi.__range_watch_stop(rw.id);
        return abi.getErr();
    }

    /// Starts the watch group
    pub fn groupStart(rw: RangeWatch) void {
        abi.__range_watch_group_start(rw.id);
    }

    /// Stops the watch group
    pub fn groupStop(rw: RangeWatch) void {
        abi.__range_watch_group_stop(rw.id);
    }
};

/// Returns the message of the most recent host error (valid until the next host call)
pub fn lastError() []const u8 {
    return abi._err[0..abi._err_len];
}
