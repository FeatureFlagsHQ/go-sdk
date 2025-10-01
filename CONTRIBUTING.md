# Contributing to FeatureFlagsHQ Go SDK

We're thrilled that you're interested in contributing to the FeatureFlagsHQ Go SDK! This guide will help you get started and ensure that your contributions align with our project standards and goals.

## 📋 Table of Contents

- [Code of Conduct](#-code-of-conduct)
- [Getting Started](#-getting-started)
- [Development Setup](#-development-setup)
- [How to Contribute](#-how-to-contribute)
- [Pull Request Process](#-pull-request-process)
- [Coding Standards](#-coding-standards)
- [Testing Guidelines](#-testing-guidelines)
- [Documentation](#-documentation)
- [Issue Reporting](#-issue-reporting)
- [SDK-Specific Guidelines](#-sdk-specific-guidelines)
- [Release Process](#-release-process)
- [Getting Help](#-getting-help)

## 🤝 Code of Conduct

This project and everyone participating in it is governed by our Code of Conduct. By participating, you are expected to uphold this code. Please report unacceptable behavior to [conduct@featureflagshq.com](mailto:conduct@featureflagshq.com).

### Our Pledge

- **Be Respectful**: Treat everyone with respect and kindness
- **Be Inclusive**: Welcome newcomers and foster an inclusive environment
- **Be Collaborative**: Work together constructively and help others learn
- **Be Professional**: Keep discussions focused and productive

## 🚀 Getting Started

### Prerequisites

Before contributing, ensure you have:

- **Go 1.19+**: [Download and install Go](https://golang.org/dl/)
- **Git**: For version control
- **A GitHub account**: For submitting pull requests
- **Basic understanding of**:
  - Go programming language and idioms
  - Feature flags and SDK patterns
  - REST APIs and HTTP clients
  - Testing methodologies

### Quick Contribution Checklist

- [ ] Fork the repository
- [ ] Create a feature branch
- [ ] Make your changes
- [ ] Write/update tests
- [ ] Ensure all tests pass
- [ ] Update documentation
- [ ] Submit a pull request

## 🛠️ Development Setup

### 1. Fork and Clone

```bash
# Fork the repository on GitHub, then clone your fork
git clone https://github.com/YOUR_USERNAME/go-sdk.git
cd go-sdk

# Add the original repository as upstream
git remote add upstream https://github.com/FeatureFlagsHQ/go-sdk.git
```

### 2. Development Environment

```bash
# Verify Go installation
go version

# Install dependencies
go mod tidy

# Verify everything works
go test ./tests/... -v
```

### 3. IDE Setup

We recommend using an IDE with Go support:

#### VS Code
```json
// .vscode/settings.json
{
    "go.testFlags": ["-v"],
    "go.coverOnSave": true,
    "go.coverageDecorator": {
        "type": "gutter"
    },
    "go.lintTool": "golangci-lint",
    "go.formatTool": "goimports"
}
```

#### GoLand
- Enable Go modules support
- Configure code style to match project settings
- Set up test runner for package-level testing

### 4. Development Tools

Install recommended development tools:

```bash
# Code formatting and imports
go install golang.org/x/tools/cmd/goimports@latest

# Linting (optional but recommended)
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Testing tools
go install gotest.tools/gotestsum@latest
```

### 5. Environment Configuration

For testing with real FeatureFlagsHQ services:

```bash
# Copy example environment file
cp .env.example .env

# Edit .env with your test credentials
export FEATUREFLAGSHQ_CLIENT_ID="your-test-client-id"
export FEATUREFLAGSHQ_CLIENT_SECRET="your-test-client-secret"
export FEATUREFLAGSHQ_ENVIRONMENT="development"
```

**Note**: Never commit real credentials. Use test/development credentials only.

## 🤝 How to Contribute

### Types of Contributions

We welcome various types of contributions:

1. **🐛 Bug Fixes**: Fix issues in existing functionality
2. **✨ New Features**: Add new capabilities to the SDK
3. **📚 Documentation**: Improve docs, examples, or guides
4. **🧪 Tests**: Improve test coverage or test quality
5. **🔧 Infrastructure**: Improve build, CI/CD, or tooling
6. **🎨 Code Quality**: Refactoring, performance improvements

### Finding Work

- **🔍 Browse Issues**: Look for issues labeled `good first issue` or `help wanted`
- **💡 Propose Features**: Open an issue to discuss new features before implementing
- **🐛 Report Bugs**: Help us identify and fix issues
- **📖 Improve Docs**: Fix typos, add examples, or clarify content

### Branch Naming Conventions

Use descriptive branch names:

```bash
# Features
git checkout -b feature/add-retry-mechanism
git checkout -b feature/improve-error-handling

# Bug fixes
git checkout -b fix/memory-leak-in-polling
git checkout -b fix/race-condition-stats

# Documentation
git checkout -b docs/add-kubernetes-examples
git checkout -b docs/improve-api-reference

# Tests
git checkout -b test/increase-coverage-validation
git checkout -b test/add-integration-tests
```

## 📥 Pull Request Process

### Before Submitting

1. **✅ Ensure tests pass**:
   ```bash
   go test ./tests/... -v
   ```

2. **✅ Check test coverage**:
   ```bash
   go test ./tests/... -coverpkg=./internal/... -cover
   ```

3. **✅ Format code**:
   ```bash
   gofmt -s -w .
   goimports -w .
   ```

4. **✅ Run linting** (if available):
   ```bash
   golangci-lint run
   ```

5. **✅ Update documentation** if needed

### Pull Request Template

When creating a pull request, please use this template:

```markdown
## 📝 Description

Brief description of what this PR does.

## 🔗 Related Issue

Fixes #123

## 🧪 Type of Change

- [ ] Bug fix (non-breaking change which fixes an issue)
- [ ] New feature (non-breaking change which adds functionality)
- [ ] Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] Documentation update
- [ ] Test improvement

## 🧪 Testing

- [ ] I have added tests that prove my fix is effective or that my feature works
- [ ] New and existing unit tests pass locally with my changes
- [ ] Test coverage remains above 75%

## 📚 Documentation

- [ ] I have updated the README.md if needed
- [ ] I have updated the API documentation if needed
- [ ] I have added/updated code comments for complex logic

## ✅ Checklist

- [ ] My code follows the project's style guidelines
- [ ] I have performed a self-review of my own code
- [ ] My changes generate no new warnings
- [ ] I have checked my code and corrected any misspellings
```

### Review Process

1. **Automated Checks**: All CI checks must pass
2. **Code Review**: At least one maintainer will review your code
3. **Testing**: Ensure comprehensive test coverage
4. **Documentation**: Verify all documentation is updated
5. **Approval**: Maintainer approval required for merge

## 📝 Coding Standards

### Go Style Guidelines

Follow standard Go conventions and idioms:

#### 1. Code Formatting

```go
// ✅ Good: Use gofmt and goimports
func (c *Client) GetBool(userID, flagName string, defaultValue bool, segments map[string]interface{}) bool {
    result := c.Get(userID, flagName, defaultValue, segments)
    if b, ok := result.(bool); ok {
        return b
    }
    return defaultValue
}

// ❌ Bad: Poor formatting
func(c*Client)GetBool(userID,flagName string,defaultValue bool,segments map[string]interface{})bool{
result:=c.Get(userID,flagName,defaultValue,segments)
if b,ok:=result.(bool);ok{return b}
return defaultValue}
```

#### 2. Naming Conventions

```go
// ✅ Good: Clear, descriptive names
type CircuitBreaker struct {
    FailureCount     int
    LastFailureTime  time.Time
    State            string
    FailureThreshold int
    RecoveryTimeout  int
}

func (c *Client) validateUserSegments(segments map[string]interface{}) map[string]interface{} {
    // Implementation
}

// ❌ Bad: Unclear or abbreviated names
type CB struct {
    FC int
    LFT time.Time
    S string
}

func (c *Client) valUsrSeg(seg map[string]interface{}) map[string]interface{} {
    // Implementation
}
```

#### 3. Error Handling

```go
// ✅ Good: Explicit error handling
func (c *Client) fetchFlags() (map[string]Flag, error) {
    resp, err := c.httpClient.Do(req)
    if err != nil {
        c.recordAPIFailure("network_errors")
        return nil, fmt.Errorf("failed to fetch flags: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 400 {
        c.recordAPIFailure("http_errors")
        return nil, fmt.Errorf("HTTP error: %d", resp.StatusCode)
    }

    // Process response...
    return flags, nil
}

// ❌ Bad: Ignoring errors
func (c *Client) fetchFlags() map[string]Flag {
    resp, _ := c.httpClient.Do(req) // Ignoring error
    // Process response...
    return flags
}
```

#### 4. Comments and Documentation

```go
// ✅ Good: Clear documentation
// GetBool evaluates a boolean feature flag for a specific user.
// It returns the flag value if found and active, otherwise returns the defaultValue.
// User segments can be provided for advanced targeting.
//
// Parameters:
//   - userID: Unique identifier for the user
//   - flagName: Name of the feature flag to evaluate
//   - defaultValue: Value to return if flag is not found or inactive
//   - segments: User attributes for segment-based targeting (can be nil)
//
// Returns:
//   - bool: The evaluated flag value or defaultValue
func (c *Client) GetBool(userID, flagName string, defaultValue bool, segments map[string]interface{}) bool {
    // Implementation
}

// ❌ Bad: No documentation or unclear comments
// gets bool
func (c *Client) GetBool(userID, flagName string, defaultValue bool, segments map[string]interface{}) bool {
    // do stuff
}
```

#### 5. Package Organization

```go
// ✅ Good: Logical package structure
package client  // Core client functionality

import (
    "github.com/FeatureFlagsHQ/go-sdk/internal/logger"     // Internal logging
    "github.com/FeatureFlagsHQ/go-sdk/internal/validation" // Input validation
    "github.com/FeatureFlagsHQ/go-sdk/internal/utils"      // Utility functions
)

// ❌ Bad: Circular dependencies or poor organization
package main // Everything in main package

import "everything"
```

### Code Quality Standards

#### 1. Function Length
- Keep functions focused and under 50 lines when possible
- Extract complex logic into helper functions
- Use descriptive function names

#### 2. Cyclomatic Complexity
- Aim for low complexity (< 10)
- Use early returns to reduce nesting
- Extract complex conditionals into named functions

#### 3. Dependency Management
- Minimize external dependencies
- Use only well-maintained, security-audited packages
- Prefer standard library when possible

## 🧪 Testing Guidelines

### Test Structure

Our test suite is organized as follows:

```
tests/
├── client_test.go          # Core client functionality
├── api_test.go            # API communication
├── validation_test.go     # Input validation
├── utils_test.go          # Utility functions
├── evaluation_test.go     # Flag evaluation logic
├── production_test.go     # Production client features
├── comprehensive_test.go  # Advanced scenarios
└── edge_cases_test.go     # Edge cases and error conditions
```

### Writing Tests

#### 1. Test Naming

```go
// ✅ Good: Descriptive test names
func TestClientGetBool_WithValidFlag_ReturnsCorrectValue(t *testing.T) {}
func TestClientGetBool_WithInvalidUserID_ReturnsDefault(t *testing.T) {}
func TestValidateUserID_WithSQLInjection_ReturnsError(t *testing.T) {}

// ❌ Bad: Unclear test names
func TestGetBool(t *testing.T) {}
func TestValidate(t *testing.T) {}
```

#### 2. Table-Driven Tests

```go
// ✅ Good: Table-driven tests for multiple scenarios
func TestValidateString(t *testing.T) {
    tests := []struct {
        name        string
        value       string
        fieldName   string
        maxLength   int
        expectError bool
        expected    string
    }{
        {
            name:        "Valid string",
            value:       "valid-string",
            fieldName:   "test_field",
            maxLength:   50,
            expectError: false,
            expected:    "valid-string",
        },
        {
            name:        "Empty string",
            value:       "",
            fieldName:   "test_field",
            maxLength:   50,
            expectError: true,
        },
        // More test cases...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := validation.ValidateString(tt.value, tt.fieldName, tt.maxLength)
            if tt.expectError {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                assert.Equal(t, tt.expected, result)
            }
        })
    }
}
```

#### 3. Mock HTTP Servers

```go
// ✅ Good: Use httptest for API testing
func TestAPIAuthentication(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Verify authentication headers
        if r.Header.Get("X-Client-ID") == "" {
            w.WriteHeader(http.StatusUnauthorized)
            return
        }

        // Return test data
        response := map[string]interface{}{
            "data": []map[string]interface{}{
                {"name": "test-flag", "value": true, "type": "bool", "is_active": true},
            },
        }
        json.NewEncoder(w).Encode(response)
    }))
    defer server.Close()

    // Test with mock server
    config := client.Config{
        ClientID:     "test-id",
        ClientSecret: "test-secret",
        APIBaseURL:   server.URL,
    }

    c, err := client.NewClient(config)
    require.NoError(t, err)
    defer c.Shutdown()

    // Test API call
    result := c.GetBool("user-123", "test-flag", false, nil)
    assert.True(t, result)
}
```

#### 4. Test Coverage Requirements

- **Minimum Coverage**: 75% overall
- **Critical Paths**: 90%+ coverage for core functionality
- **Error Handling**: Test all error conditions
- **Edge Cases**: Include boundary conditions and invalid inputs

```bash
# Check coverage
go test ./tests/... -coverpkg=./internal/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

# Coverage by function
go tool cover -func=coverage.out
```

#### 5. Performance Tests

```go
// ✅ Good: Benchmark critical operations
func BenchmarkClientGetBool(b *testing.B) {
    client := setupTestClient(b)
    defer client.Shutdown()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        client.GetBool("user-123", "test-flag", false, nil)
    }
}

func BenchmarkEvaluationPerformance(b *testing.B) {
    client := setupTestClient(b)
    defer client.Shutdown()

    segments := map[string]interface{}{
        "plan": "premium",
        "region": "us-east",
        "age": 25,
    }

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        client.GetBool("user-123", "complex-flag", false, segments)
    }
}
```

### Test Commands

```bash
# Run all tests
go test ./tests/... -v

# Run tests with coverage
go test ./tests/... -coverpkg=./internal/... -cover

# Run specific test
go test ./tests/... -run TestClientGetBool -v

# Run benchmarks
go test ./tests/... -bench=. -benchmem

# Run tests with race detection
go test ./tests/... -race

# Generate coverage report
go test ./tests/... -coverpkg=./internal/... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## 📚 Documentation

### Documentation Standards

#### 1. Code Documentation

```go
// ✅ Good: Comprehensive package documentation
// Package featureflagshq provides a Go SDK for FeatureFlagsHQ.
//
// This package offers feature flag evaluation with advanced capabilities
// including user segmentation, percentage rollouts, circuit breakers,
// and comprehensive metrics collection.
//
// Basic usage:
//
//	config := featureflagshq.Config{
//		ClientID:     "your-client-id",
//		ClientSecret: "your-client-secret",
//		Environment:  "production",
//	}
//
//	client, err := featureflagshq.NewClient(config)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer client.Shutdown()
//
//	enabled := client.GetBool("user-123", "new-feature", false, nil)
//
// For more information, see: https://docs.featureflagshq.com
package featureflagshq
```

#### 2. README Updates

When adding features, update:
- Installation instructions (if needed)
- Usage examples
- API reference
- Configuration options
- Best practices

#### 3. Example Code

```go
// ✅ Good: Complete, runnable examples
// Example_basicUsage demonstrates basic SDK usage
func Example_basicUsage() {
    config := featureflagshq.Config{
        ClientID:     "demo-client-id",
        ClientSecret: "demo-client-secret",
        OfflineMode:  true, // For demo purposes
    }

    client, err := featureflagshq.NewClient(config)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }
    defer client.Shutdown()

    // Evaluate a boolean flag
    enabled := client.GetBool("user-123", "new-feature", false, nil)
    fmt.Printf("Feature enabled: %t\n", enabled)

    // Output:
    // Feature enabled: false
}
```

### Documentation Checklist

- [ ] Public functions have godoc comments
- [ ] Package documentation is comprehensive
- [ ] Examples are runnable and tested
- [ ] README is updated for new features
- [ ] Breaking changes are documented
- [ ] Migration guides for major changes

## 🐛 Issue Reporting

### Bug Reports

When reporting bugs, please include:

1. **🔍 Clear Description**: What happened vs. what you expected
2. **🔧 Environment**: Go version, OS, SDK version
3. **📝 Reproduction Steps**: Minimal code to reproduce the issue
4. **📊 Logs/Output**: Relevant error messages or logs
5. **🎯 Impact**: How critical is this issue?

#### Bug Report Template

```markdown
## 🐛 Bug Description

Brief description of the bug.

## 🔄 Steps to Reproduce

1. Create client with config X
2. Call method Y with parameters Z
3. Observe unexpected behavior

## 🎯 Expected Behavior

What should happen.

## 📱 Actual Behavior

What actually happens.

## 🖥️ Environment

- Go version: `go version`
- OS: macOS/Linux/Windows
- SDK version: v1.0.0
- Dependencies: (if relevant)

## 📝 Code Sample

```go
// Minimal reproduction case
func main() {
    // Your code here
}
```

## 📊 Additional Context

Any other relevant information.
```

### Feature Requests

For feature requests, please:

1. **💡 Describe the use case** clearly
2. **🎯 Explain the business value**
3. **🔍 Research existing solutions**
4. **💬 Propose an API** (if applicable)
5. **🤝 Offer to implement** (if possible)

## 🚀 SDK-Specific Guidelines

### Performance Considerations

- **⚡ Minimize Allocations**: Reuse objects where possible
- **🔄 Concurrent Safety**: Ensure thread-safe operations
- **📊 Memory Efficiency**: Monitor memory usage in long-running applications
- **⏱️ Latency Goals**: Keep flag evaluation under 1ms

### Backward Compatibility

- **📦 Semantic Versioning**: Follow semver strictly
- **⚠️ Deprecation Policy**: Deprecated features supported for 2 major versions
- **📋 Migration Guides**: Provide clear upgrade paths
- **🧪 Compatibility Tests**: Test against multiple Go versions

### Security Guidelines

- **🔒 Input Validation**: Validate all user inputs
- **🛡️ Secrets Management**: Never log sensitive information
- **🔐 Secure Defaults**: Use secure configurations by default
- **🚨 Vulnerability Response**: Report security issues privately

### API Design Principles

- **🎯 Consistency**: Follow established patterns
- **📝 Clarity**: Prefer explicit over implicit
- **🔧 Flexibility**: Support advanced use cases
- **🚀 Performance**: Optimize for common use cases

## 🚀 Release Process

### Version Numbering

We follow [Semantic Versioning](https://semver.org/):

- **MAJOR**: Breaking changes
- **MINOR**: New features (backward compatible)
- **PATCH**: Bug fixes (backward compatible)

### Release Checklist

1. **✅ Update Version**: Update version in constants.go
2. **📝 Update CHANGELOG**: Document all changes
3. **🧪 Run Full Test Suite**: Ensure all tests pass
4. **📊 Check Coverage**: Maintain coverage requirements
5. **📚 Update Documentation**: README, examples, etc.
6. **🏷️ Create Git Tag**: Tag the release
7. **🚀 Publish Release**: Create GitHub release

### Branching Strategy

- **`main`**: Stable, production-ready code
- **`develop`**: Integration branch for features
- **`feature/*`**: Individual feature development
- **`hotfix/*`**: Critical bug fixes for production

## 🆘 Getting Help

### Community Support

- **💬 GitHub Discussions**: For questions and community support
- **🐛 GitHub Issues**: For bug reports and feature requests
- **📖 Documentation**: Comprehensive guides and API reference
- **💡 Stack Overflow**: Use tag `featureflagshq-go`

### Maintainer Contact

- **📧 Email**: opensource@featureflagshq.com
- **🐦 Twitter**: [@FeatureFlagsHQ](https://twitter.com/FeatureFlagsHQ)
- **💼 LinkedIn**: [FeatureFlagsHQ](https://linkedin.com/company/featureflagshq)

### Response Times

- **🚨 Critical Issues**: 24 hours
- **🐛 Bug Reports**: 3-5 business days
- **✨ Feature Requests**: 1-2 weeks
- **❓ Questions**: 1-3 business days

---

## 🙏 Thank You

Thank you for contributing to the FeatureFlagsHQ Go SDK! Your contributions help make feature flag management better for developers worldwide.

**Happy Coding! 🚀**