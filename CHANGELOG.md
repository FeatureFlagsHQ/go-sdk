# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2024-01-XX

### Added
- Initial release of FeatureFlagsHQ Go SDK
- Feature flag evaluation with multiple data types (bool, string, int, float, JSON)
- User segmentation and percentage rollouts
- Circuit breaker pattern for resilience
- Rate limiting protection
- Comprehensive metrics and analytics
- Offline mode support
- Security-first design with input validation
- Production-ready client with validation
- Background workers for flag polling and log uploading
- Graceful shutdown and error handling

### Features
- **Client Management**: Create and manage SDK clients with comprehensive configuration
- **Flag Evaluation**: Support for boolean, string, integer, float, and JSON flags
- **User Targeting**: Advanced user segmentation with multiple comparison operators
- **Rollout Control**: Percentage-based feature rollouts with consistent user assignment
- **Resilience**: Circuit breaker pattern with automatic recovery
- **Security**: Input validation, SQL injection protection, and sensitive data filtering
- **Observability**: Detailed metrics, health checks, and performance tracking
- **Flexibility**: Offline mode, custom callbacks, and environment variable configuration

### Security
- Input validation for all user-provided data
- SQL injection pattern detection
- Sensitive data filtering in logs
- HMAC-based API authentication
- Rate limiting to prevent abuse

### Performance
- Concurrent-safe operations with proper locking
- Memory-efficient flag storage and evaluation
- Background workers for non-blocking operations
- Connection pooling and keep-alive for HTTP clients
- Efficient user hash-based rollout calculations