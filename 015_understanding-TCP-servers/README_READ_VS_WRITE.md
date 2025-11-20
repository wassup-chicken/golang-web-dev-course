# Read vs Write on TCP Connections

## The Core Concept

**TCP connections are bidirectional streams:**

- **WRITE** = sending data TO the connection (you → remote)
- **READ** = receiving data FROM the connection (remote → you)

## Your Examples

### 01_write - Server WRITES only

```
Server: conn.Write() or fmt.Fprintf(conn, ...)
        ↓
        [sends data]
        ↓
Client: receives the data
```

- Server sends messages to client
- Client receives (reads) those messages
- Server doesn't read anything

### 02_read - Server READS only

```
Client: sends data
        ↓
        [receives data]
        ↓
Server: scanner.Scan() or conn.Read()
```

- Client sends messages
- Server receives (reads) those messages
- Server doesn't write anything back

### 03_read-write - Server READS and WRITES

```
Client sends → Server reads → Server writes → Client receives
     ↓              ↓              ↓              ↓
  "hello"    scanner.Scan()  fmt.Fprintf()   "I heard..."
```

- Bidirectional communication
- Server reads what client sends
- Server writes a response back
- Client can read the response

### 05_dial-read - Client READS

```
Server writes → Client reads
     ↓              ↓
  "Hello..."   io.ReadAll()
```

- Client connects to server
- Client reads what server sends
- Works with 01_write example

## Memory Aid

Think of `conn` as a **pipe**:

- **Write to conn** = putting data INTO the pipe (sending)
- **Read from conn** = taking data OUT of the pipe (receiving)

From the server's perspective:

- `fmt.Fprintf(conn, "hello")` = server writes "hello" → client receives it
- `scanner.Scan()` = server reads what client sent

## Why 03_read-write blocks

The `scanner.Scan()` loop keeps waiting for more data because:

- TCP is a **stream** (not message-based)
- The connection stays open
- Scanner doesn't know when client is "done" until connection closes
- That's why the code after the loop never executes (unless client closes connection)
