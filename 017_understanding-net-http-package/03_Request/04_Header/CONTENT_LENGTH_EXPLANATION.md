# How Content-Length is Calculated

## The Formula

**Content-Length = Number of bytes in the HTTP request body**

It's simply the byte count of the entire body string.

## For Form Submissions

When you submit a form with `method="POST"`, the browser:

1. **URL-encodes** the form data
2. **Counts the bytes** of the encoded string
3. **Sends that count** in the `Content-Length` header

## Example Calculation

### Your Form:

```html
<form action="/" method="POST">
  <input type="text" name="fname" placeholder="first name" />
  <input type="submit" name="submit-btn" value="onda button" />
</form>
```

### If user types "John" in fname:

**Step 1: Browser creates the body string**

```
fname=John&submit-btn=onda+button
```

**Step 2: Count each byte**

```
fname=John&submit-btn=onda+button
||||||||||||||||||||||||||||||||
12345678901234567890123456789012
```

Let's count:

- `fname=John` = 9 bytes (f-n-a-m-e-=-J-o-h-n)
- `&` = 1 byte
- `submit-btn=onda+button` = 22 bytes
  - `submit-btn` = 10 bytes
  - `=` = 1 byte
  - `onda` = 4 bytes
  - `+` = 1 byte (space encoded as `+`)
  - `button` = 6 bytes

**Total: 9 + 1 + 22 = 32 bytes**

### URL Encoding Rules

- **Spaces** → encoded as `+` (or `%20`)
- **Special characters** → encoded as `%XX` (hex)
- **Everything else** → stays as-is

### Different Input Values = Different Lengths

| User Input  | Body String                              | Content-Length |
| ----------- | ---------------------------------------- | -------------- |
| "John"      | `fname=John&submit-btn=onda+button`      | 32 bytes       |
| "Mary"      | `fname=Mary&submit-btn=onda+button`      | 32 bytes       |
| "Alice"     | `fname=Alice&submit-btn=onda+button`     | 33 bytes       |
| "Bob Smith" | `fname=Bob+Smith&submit-btn=onda+button` | 38 bytes       |

Notice: "Bob Smith" has a space, which becomes `+` (1 byte), so it's 38 bytes total.

## How to Verify

You can check this in Go:

```go
body := "fname=John&submit-btn=onda+button"
contentLength := len(body)  // = 32
```

Or in JavaScript:

```javascript
const body = "fname=John&submit-btn=onda+button";
const contentLength = new Blob([body]).size; // = 32
```

## Why 35?

If you're seeing 35, the user probably typed something longer than "John". For example:

- "Johnny" = 6 bytes → total would be 33
- "John Doe" = 8 bytes (space becomes +) → total would be 35!

Let's verify "John Doe":

```
fname=John+Doe&submit-btn=onda+button
|||||||||||||||||||||||||||||||||||
12345678901234567890123456789012345
```

Count:

- `fname=John+Doe` = 13 bytes
- `&` = 1 byte
- `submit-btn=onda+button` = 22 bytes

**Total: 13 + 1 + 22 = 35 bytes** ✓

## Key Points

1. **Content-Length counts BYTES, not characters**

   - In UTF-8, most ASCII characters = 1 byte
   - Special characters might be multiple bytes

2. **URL encoding affects the count**

   - Space → `+` (still 1 byte)
   - Special chars → `%XX` (3 bytes each)

3. **The browser calculates this automatically**

   - You don't need to calculate it manually
   - Go's `http` package reads it from the header

4. **It's the body size ONLY**
   - Headers are NOT included
   - Just the data after the blank line
