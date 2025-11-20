# Why "Code got here" Never Executes

## The Problem

```go
func handle(conn net.Conn) {
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {          // ← This loop blocks forever
		ln := scanner.Text()
		fmt.Println(ln)
	}
	defer conn.Close()
	
	// we never get here ← WHY?
	fmt.Println("Code got here.")
}
```

## What's Happening

### Step-by-Step Execution:

1. **Client connects** → Server accepts connection
2. **Server enters loop**: `for scanner.Scan() { ... }`
3. **`scanner.Scan()` blocks** waiting for data from client
4. **Client sends data** → Scanner reads it, prints it
5. **Loop continues**: `scanner.Scan()` is called again
6. **Scanner blocks again** waiting for MORE data
7. **Connection stays open** → Scanner keeps waiting
8. **Loop never exits** → Code after loop never runs

### Why Scanner Doesn't Know When to Stop

**TCP is a STREAM, not message-based:**

```
TCP Stream:
[data][data][data][data]... ← No end marker!
```

- Unlike files (which have EOF), TCP streams don't have a natural "end"
- `scanner.Scan()` only stops when:
  - Connection closes (client calls `conn.Close()`)
  - Error occurs
  - Deadline/timeout is reached
- If connection stays open, scanner waits forever

## Visual Flow

```
Client                    Server
  |                         |
  |---[connects]----------->|
  |                         | handle(conn) starts
  |                         | scanner.Scan() ← waiting...
  |---[sends "hello"]------>|
  |                         | Reads "hello", prints it
  |                         | scanner.Scan() ← waiting again...
  |                         | (connection still open)
  |                         | (scanner keeps waiting)
  |                         | (loop never exits)
  |                         | (code after loop never runs)
```

## Solutions

### Solution 1: Client Closes Connection
```go
// Client side
conn, _ := net.Dial("tcp", "localhost:8080")
fmt.Fprintf(conn, "hello\n")
conn.Close()  // ← This makes scanner.Scan() return false
```

### Solution 2: Set Deadline (Example 04)
```go
func handle(conn net.Conn) {
	conn.SetDeadline(time.Now().Add(10 * time.Second))  // ← Timeout after 10s
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		// ...
	}
	// Now we get here after timeout!
}
```

### Solution 3: Protocol-Based (HTTP does this)
- HTTP sends headers + body, then closes connection
- Server reads until connection closes
- This is why browsers work with example 02_read

## Key Takeaway

**TCP streams don't have an "end" until the connection closes.**

`scanner.Scan()` will keep waiting for more data as long as the connection is open. The scanner only knows it's "done" when:
- The connection closes (EOF)
- An error occurs
- A deadline/timeout expires

This is why the code after the loop never executes - the loop never exits!

