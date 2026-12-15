git switch main && git pull
bun install --frozen-lockfile && bun run build

# Vet iOS
sdk=$(xcrun --sdk iphoneos --show-sdk-path)
GOOS=ios GOARCH=arm64 CGO_ENABLED=1 CC="$(xcrun --sdk iphoneos --find clang) -isysroot $sdk -arch arm64 -miphoneos-version-min=16.0" go vet ./...

# Downloads and the SQLite plugin's native module
go run ./internal/prefetch
go run ./cmd/mygo native build -target host plugins/sqlite/internal/sqlitecore

# Go tests
MYGO_GENERATOR_ACCEPTANCE=1 go test -timeout 20m $(go list ./... | grep -v '/internal/e2e$')

# Native libraries and modules
go run ./cmd/mygo native build -target host examples/rust-native
MYGO_NATIVE_TESTS=1 go test -count=1 ./examples/rust-native/...
go run ./cmd/mygo native build -target host -lang swift native/internal/roundtrip/uses
go test -count=1 ./native/internal/roundtrip/...
for lang in rust zig; do
  go run ./cmd/mygo native build -target host -lang $lang native/internal/roundtrip
  go test -count=1 -v ./native/internal/roundtrip | grep -E -- '--- (SKIP|FAIL)' && echo "$lang FAILED"
done

# iOS app and the example's native modules
go run ./cmd/mygo build -platform ios/simulator examples/counter-native
(cd examples/native-module && for m in language motion places; do go run ../../cmd/mygo native check modules/$m; done)

# Bun and the Notes app
bun run test && bun run typecheck
(cd examples/framework-notes && go run ../../framework/cmd/framework generate --check)

# GUI tests: they open windows, so leave the mouse and keyboard alone
MYGO_E2E=1 go test ./internal/e2e
