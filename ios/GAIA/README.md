# GAIA for iOS

GAIA is an outcome-first personal AI assistant concept. The app organizes AI work around goals, progress, approvals, and finished outputs instead of presenting an empty chat screen.

## Product principles

- Ask for an outcome in plain language.
- Show a plan before sensitive or external actions.
- Keep long-running work visible and interruptible.
- Put files, research, images, and other deliverables in one library.
- Make connected services and permissions easy to understand.
- Require explicit approval before sending, publishing, purchasing, or changing data.

## Run

```bash
cd ios/GAIA
xcodegen generate
xcodebuild \
  -project GAIA.xcodeproj \
  -scheme GAIA \
  -sdk iphonesimulator \
  -destination 'platform=iOS Simulator,name=iPhone 17' \
  build
```

The current app is a local interactive product prototype. It demonstrates the core experience and uses sample data while the Hermes/GAIA mobile API contract is defined.
