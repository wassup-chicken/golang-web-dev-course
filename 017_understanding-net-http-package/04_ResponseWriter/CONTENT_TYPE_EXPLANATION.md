# Content-Type Header Explained

## What It Does

`w.Header().Set("Content-Type", ...)` tells the browser **what type of data** you're sending in the response body.

## How It Works

### Your Code:
```go
w.Header().Set("Content-Type", "text/html; charset=utf-8")
fmt.Fprintln(w, "<h1>Any code you want in this func</h1>")
```

### What Gets Sent:
```
HTTP/1.1 200 OK
Content-Type: text/html; charset=utf-8

<h1>Any code you want in this func</h1>
```

The browser reads the `Content-Type` header and says: "Oh, this is HTML, I should render it as a web page!"

## Common Content Types

| Content-Type | What Browser Does |
|--------------|-------------------|
| `text/html` | Renders as HTML page |
| `text/plain` | Displays as plain text |
| `application/json` | Parses as JSON (may download or display) |
| `text/css` | Treats as CSS stylesheet |
| `application/javascript` | Executes as JavaScript |
| `image/png` | Displays as image |
| `application/pdf` | Opens PDF viewer |
| `text/xml` | Parses as XML |

## Examples

### Example 1: HTML (Your Current Code)
```go
w.Header().Set("Content-Type", "text/html; charset=utf-8")
fmt.Fprintln(w, "<h1>Hello</h1>")
```
**Result:** Browser renders `<h1>Hello</h1>` as a heading

### Example 2: Plain Text
```go
w.Header().Set("Content-Type", "text/plain")
fmt.Fprintln(w, "<h1>Hello</h1>")
```
**Result:** Browser displays the literal text `<h1>Hello</h1>` (doesn't render HTML)

### Example 3: JSON
```go
w.Header().Set("Content-Type", "application/json")
fmt.Fprintln(w, `{"name": "John"}`)
```
**Result:** Browser knows it's JSON and can parse it

### Example 4: No Content-Type Set
```go
// No Content-Type header
fmt.Fprintln(w, "<h1>Hello</h1>")
```
**Result:** Go automatically detects content and sets `Content-Type: text/plain` (or guesses based on first 512 bytes)

## Important Notes

1. **Must set BEFORE writing body**
   ```go
   // ✅ Correct
   w.Header().Set("Content-Type", "text/html")
   fmt.Fprintln(w, "<h1>Hello</h1>")
   
   // ❌ Wrong - too late!
   fmt.Fprintln(w, "<h1>Hello</h1>")
   w.Header().Set("Content-Type", "text/html")  // Won't work!
   ```

2. **Charset is optional but recommended**
   ```go
   // Both work:
   w.Header().Set("Content-Type", "text/html")
   w.Header().Set("Content-Type", "text/html; charset=utf-8")
   ```

3. **Go's automatic detection**
   - If you don't set Content-Type, Go tries to detect it
   - It looks at the first 512 bytes of what you write
   - But it's better to be explicit!

## Real-World Flow

```
Server                          Browser
  |                                |
  | Sets Content-Type header       |
  | "text/html"                    |
  |                                |
  | Sends body: "<h1>Hi</h1>"     |
  |------------------------------->|
  |                                | Reads header
  |                                | "Oh, it's HTML!"
  |                                | Renders as web page
  |                                | Shows: Hi (as heading)
```

## Key Takeaway

**You're telling the browser: "Hey, this response body is HTML (or JSON, or plain text, etc.), so please handle it accordingly!"**

The browser trusts your Content-Type header and uses it to decide how to display/process the response.

