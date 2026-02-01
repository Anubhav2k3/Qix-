# 🤝 Contributing to Qix

Thank you for considering contributing to Qix! This document provides guidelines and instructions for contributing.

---

## 🎯 Ways to Contribute

1. **Report Bugs** - Found a bug? Let us know!
2. **Suggest Features** - Have an idea? We'd love to hear it!
3. **Submit Pull Requests** - Code contributions are welcome
4. **Improve Documentation** - Help make docs clearer
5. **Share Qix** - Tell others about the project

---

## 🐛 Reporting Bugs

When reporting bugs, please include:

- **Qix version** (`qix version`)
- **Operating System** (Linux, macOS, Windows)
- **Go version** (`go version`)
- **Steps to reproduce** the bug
- **Expected behavior** vs **actual behavior**
- **Error messages** or logs if any

**Example:**
```
**Bug**: Server crashes when sharing large files

**Environment:**
- Qix v1.0.0
- Ubuntu 22.04
- Go 1.21

**Steps:**
1. Run `qix share largefile.mp4` (5GB)
2. Download from phone
3. Server crashes after 50% transfer

**Error:**
panic: runtime error: index out of range
```

---

## 💡 Suggesting Features

When suggesting features, please include:

- **Use case** - What problem does it solve?
- **Proposed solution** - How should it work?
- **Alternatives** - Other approaches you considered
- **Examples** - Screenshots, mockups, or code examples

---

## 🔧 Development Setup

### Prerequisites

- Go 1.21 or higher
- Git
- Make (optional, but recommended)

### Getting Started

1. **Fork the repository**

2. **Clone your fork**
   ```bash
   git clone https://github.com/YOUR_USERNAME/qix.git
   cd qix
   ```

3. **Create a branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

4. **Build and test**
   ```bash
   make build
   ./qix share README.md
   ```

---

## 📝 Code Guidelines

### Go Best Practices

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` to format code
- Add comments for exported functions
- Keep functions focused and small
- Handle errors properly

### Project Structure

```
qix/
├── main.go              # Entry point
├── cmd/                 # Commands
│   ├── share.go
│   └── start.go
├── internal/            # Internal packages
│   ├── network/
│   └── utils/
```

**Rules:**
- New commands go in `cmd/`
- Utilities go in `internal/utils/`
- Network code goes in `internal/network/`
- Don't expose internal packages

### Code Style

**Good:**
```go
// GetFileIcon returns an emoji icon based on file extension
func GetFileIcon(filename string) string {
    ext := strings.ToLower(filepath.Ext(filename))
    
    if icon, ok := iconMap[ext]; ok {
        return icon
    }
    
    return "📄" // Default
}
```

**Avoid:**
```go
func get_file_icon(f string) string { // Use camelCase
    // No comments
    return iconMap[filepath.Ext(f)] // No error handling
}
```

---

## ✅ Pull Request Process

1. **Update your branch**
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```

2. **Test your changes**
   ```bash
   make build
   make test
   make fmt
   ```

3. **Commit your changes**
   ```bash
   git add .
   git commit -m "feat: add QR code generation"
   ```

   **Commit message format:**
   - `feat:` - New feature
   - `fix:` - Bug fix
   - `docs:` - Documentation changes
   - `refactor:` - Code refactoring
   - `test:` - Adding tests
   - `chore:` - Maintenance tasks

4. **Push to your fork**
   ```bash
   git push origin feature/your-feature-name
   ```

5. **Create Pull Request**
   - Go to GitHub
   - Click "New Pull Request"
   - Describe your changes
   - Link related issues

### PR Checklist

- [ ] Code follows project style
- [ ] Comments added for complex code
- [ ] Documentation updated
- [ ] Tests added/updated
- [ ] All tests pass
- [ ] No merge conflicts

---

## 🧪 Testing

### Running Tests

```bash
make test
```

### Writing Tests

Place tests in `*_test.go` files:

```go
package utils

import "testing"

func TestFormatBytes(t *testing.T) {
    tests := []struct {
        bytes    int64
        expected string
    }{
        {1024, "1.0 KB"},
        {1048576, "1.0 MB"},
        {1073741824, "1.0 GB"},
    }

    for _, tt := range tests {
        result := FormatBytes(tt.bytes)
        if result != tt.expected {
            t.Errorf("FormatBytes(%d) = %s; want %s", 
                tt.bytes, result, tt.expected)
        }
    }
}
```

---

## 📚 Documentation

### Code Documentation

- Add comments for all exported functions
- Use examples in comments when helpful
- Keep comments up-to-date with code

### README Updates

When adding features:
- Update feature list
- Add usage examples
- Update command reference
- Add to roadmap if future enhancement

---

## 🎨 UI/UX Changes

When modifying the web interface:

1. **Test on multiple devices**
   - Desktop browsers
   - Mobile browsers (iOS Safari, Chrome, Firefox)
   - Different screen sizes

2. **Follow design principles**
   - Keep gradient theme (indigo → purple → pink)
   - Maintain responsive design
   - Use emojis consistently
   - Ensure accessibility

3. **Performance**
   - Minimize CSS/JS
   - Optimize images
   - Test with slow connections

---

## 🚀 Release Process

(For maintainers)

1. Update version in `main.go`
2. Update `CHANGELOG.md`
3. Tag release: `git tag v1.x.x`
4. Build all platforms: `make build-all`
5. Create GitHub release
6. Update documentation

---

## 💬 Communication

- **GitHub Issues** - Bug reports and feature requests
- **GitHub Discussions** - Questions and general discussion
- **Pull Requests** - Code review and discussion

---

## 📜 Code of Conduct

### Our Pledge

We are committed to providing a welcoming and inclusive environment for everyone.

### Our Standards

**Positive behavior:**
- Being respectful and inclusive
- Accepting constructive criticism
- Focusing on what's best for the community
- Showing empathy

**Unacceptable behavior:**
- Harassment or discriminatory language
- Personal attacks
- Publishing private information
- Other unprofessional conduct

---

## ❓ Questions?

- Check existing issues and discussions
- Read the documentation
- Ask in GitHub Discussions
- Reach out to maintainers

---

## 🙏 Thank You!

Your contributions make Qix better for everyone. We appreciate your time and effort!

---

**Happy Coding! 🚀**
