/** @type {import('next').NextConfig} */
const nextConfig = {
  // A self-contained server in .next/standalone, which the Dockerfile copies.
  output: 'standalone',
  // The Gaia client reads its .proto file from disk, next to its own code. Both
  // lines are needed: bundling the client moves its code away from the file, and
  // standalone output copies only the files it can see being imported.
  serverExternalPackages: ['@stain-win/gaia-client'],
  outputFileTracingIncludes: {
    '/*': ['./node_modules/@stain-win/gaia-client/proto/**/*']
  },
  poweredByHeader: false
}

export default nextConfig
