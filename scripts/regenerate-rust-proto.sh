#!/bin/bash
# Regenerate Rust protobuf code from proto files
# Usage: ./scripts/regenerate-rust-proto.sh

set -e

echo "🔄 Regenerating Rust protobuf code..."

# Navigate to project root
cd "$(dirname "$0")/.."

# Copy proto file to Rust lib
echo "📄 Copying proto file to libs/rust/proto/..."
mkdir -p libs/rust/proto
cp proto/gaia-client.proto libs/rust/proto/
echo "✓ Proto file copied"

# Regenerate proto code
echo "⚙️  Regenerating proto code..."
cd libs/rust
# Cargo's target/ layout is not a stable interface (it changed in 1.100), so
# ask cargo where the build script wrote its output. Requires jq.
BUILD_JSON=$(mktemp)
trap 'rm -f "$BUILD_JSON"' EXIT
REGENERATE_PROTO=1 cargo build --features regenerate-proto \
    --message-format=json-render-diagnostics > "$BUILD_JSON"

# Find and copy generated proto
echo "📝 Copying generated code to src/proto.rs..."
OUT_DIR=$(jq -r 'select(.reason == "build-script-executed" and (.package_id | contains("gaia-client"))) | .out_dir' "$BUILD_JSON")
PROTO_FILE="$OUT_DIR/gaia.rs"

if [ -f "$PROTO_FILE" ]; then
    cp "$PROTO_FILE" src/proto.rs
    echo "✓ Generated proto copied from: $PROTO_FILE"
else
    echo "✗ Error: Generated proto file not found"
    echo "Make sure protoc is installed and the build succeeded"
    exit 1
fi

# Show summary
echo ""
echo "✅ Proto code regeneration complete!"
echo ""
echo "📊 Summary:"
echo "   - Proto file: proto/gaia-client.proto"
echo "   - Generated: src/proto.rs ($(wc -l < src/proto.rs) lines)"
echo ""
echo "📌 Next steps:"
echo "   1. Review the changes: git diff src/proto.rs"
echo "   2. Test the library: cargo test"
echo "   3. Commit changes: git add src/proto.rs && git commit -m 'chore: regenerate proto code'"
echo ""

