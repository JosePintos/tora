import type { CodegenConfig } from '@graphql-codegen/cli'

// Reads the API's schema and the queries in src/, and writes their types to
// src/api/generated/. Run `pnpm codegen` after changing either one, and commit
// the result: CI generates again and fails if anything differs.
const config: CodegenConfig = {
  schema: '../api/internal/interfaces/graphql/schema/*.graphqls',
  documents: ['src/**/*.{ts,tsx}', '!src/**/*.test.{ts,tsx}', '!src/test/**', '!src/api/generated/**'],
  generates: {
    'src/api/generated/': {
      preset: 'client',
      presetConfig: { fragmentMasking: false, gqlTagName: 'gql' },
      config: {
        // Queries stay plain strings at run time, so `graphql` isn't in the bundle.
        documentMode: 'string',
        useTypeImports: true,
        scalars: { ID: 'string' },
      },
    },
  },
}

export default config
