# Contributing to MTProto Proxy Enhanced (MTPP)

Thank you for your interest in contributing to MTPP! This document provides guidelines and instructions for contributing.

## Code of Conduct

This project adheres to a code of conduct that values respect, collaboration, and constructive feedback. By participating, you agree to uphold these values.

## Getting Started

### Prerequisites

- Go 1.22 or higher
- Git
- Linux development environment (Ubuntu, Debian, CentOS, or RHEL-based)
- Basic understanding of:
  - Go programming
  - MTProto protocol basics
  - Linux system administration
  - Systemd services

### Setting Up Development Environment

1. **Fork and clone the repository**:

```bash
git clone https://github.com/YOUR_USERNAME/mtpp.git
cd mtpp
```

2. **Install dependencies**:

```bash
make deps
```

3. **Build the project**:

```bash
make build
```

4. **Run tests**:

```bash
make test
```

## Development Workflow

### Branch Naming

Use descriptive branch names:

- `feature/add-something` - New features
- `fix/bug-description` - Bug fixes
- `docs/update-readme` - Documentation updates
- `refactor/improve-code` - Code refactoring

### Commit Messages

Follow conventional commit format:

```
type(scope): subject

body (optional)

footer (optional)
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `refactor`: Code refactoring
- `test`: Adding tests
- `chore`: Maintenance tasks

Example:

```
feat(installer): add support for Rocky Linux

- Detect Rocky Linux distribution
- Add specific package installation logic
- Update documentation

Closes #123
```

### Code Style

- Follow standard Go conventions
- Run `make format` before committing
- Run `make lint` and fix any issues
- Keep functions small and focused
- Add comments for complex logic
- Use descriptive variable and function names

### Testing

- Write unit tests for new functionality
- Ensure all tests pass: `make test`
- Test on multiple Linux distributions if possible
- Test edge cases and error conditions

## Project Structure

```
mtpp/
├── cmd/mtpp/              # Main application
├── pkg/                   # Public packages
│   ├── installer/         # Installation logic
│   ├── config/           # Configuration management
│   ├── menu/             # Interactive menu
│   ├── proxy/            # Proxy lifecycle
│   ├── system/           # System integration
│   └── obfuscation/      # Obfuscation logic
├── internal/             # Private packages
│   ├── constants/        # Constants
│   └── utils/            # Utilities
├── docs/                 # Additional documentation
└── tests/                # Integration tests
```

## Adding New Features

### 1. Discuss First

For major features, open an issue first to discuss:
- Use case and requirements
- Design approach
- Potential impacts

### 2. Implementation Guidelines

- Follow the existing architecture (see `Architecture.md`)
- Maintain backward compatibility
- Add appropriate error handling
- Update documentation
- Add tests

### 3. Example: Adding a New Obfuscation Mode

```go
// pkg/obfuscation/newmode.go
package obfuscation

type NewModeConfig struct {
    // Configuration fields
}

func (n *NewModeConfig) Apply() error {
    // Implementation
    return nil
}

func (n *NewModeConfig) Validate() error {
    // Validation
    return nil
}
```

## Documentation

- Update README.md for user-facing changes
- Update Architecture.md for architectural changes
- Add inline comments for complex code
- Update USECASE.md if adding new use cases

## Pull Request Process

### Before Submitting

1. **Update your fork**:

```bash
git fetch upstream
git rebase upstream/main
```

2. **Run checks**:

```bash
make format
make lint
make test
```

3. **Update documentation**

4. **Test thoroughly**

### Submitting PR

1. Push to your fork
2. Create pull request on GitHub
3. Fill out the PR template completely
4. Link related issues
5. Request review

### PR Template

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
- [ ] Unit tests added/updated
- [ ] Manual testing performed
- [ ] Tested on multiple distributions

## Checklist
- [ ] Code follows style guidelines
- [ ] Self-review completed
- [ ] Comments added for complex code
- [ ] Documentation updated
- [ ] No new warnings generated
- [ ] Tests pass locally
```

### Review Process

- Maintainers will review within 1-3 days
- Address feedback promptly
- Keep discussions respectful
- Update PR based on feedback

## Areas for Contribution

### High Priority

- [ ] Additional obfuscation techniques
- [ ] Web-based management interface
- [ ] Multi-instance support
- [ ] Automated testing suite
- [ ] Performance optimizations

### Documentation

- [ ] Video tutorials
- [ ] Advanced configuration guides
- [ ] Troubleshooting guides
- [ ] Translations

### Bug Fixes

- Check the [Issues](https://github.com/magetaba/mtpp/issues) page
- Look for `good first issue` labels
- Fix and submit PR

## Security Issues

**DO NOT** open public issues for security vulnerabilities.

Instead:
1. Email security concerns to: [security@example.com]
2. Include detailed description
3. Provide proof of concept if possible
4. Allow time for patch before disclosure

## Getting Help

- GitHub Issues: Bug reports and feature requests
- GitHub Discussions: General questions and ideas
- Documentation: Check README.md and Architecture.md

## License

By contributing, you agree that your contributions will be licensed under the same license as the project (GPLv2/LGPLv2).

## Recognition

Contributors will be recognized in:
- CONTRIBUTORS.md file
- Release notes for significant contributions
- GitHub contributors page

## Questions?

Feel free to reach out:
- Open a GitHub Discussion
- Comment on relevant issues
- Contact maintainers

---

Thank you for contributing to MTPP! 🚀

