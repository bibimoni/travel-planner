import prettier from 'eslint-plugin-prettier';
import nextTs from 'eslint-config-next/typescript';
import perfectionist from 'eslint-plugin-perfectionist';
import { defineConfig, globalIgnores } from 'eslint/config';
import nextVitals from 'eslint-config-next/core-web-vitals';

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  // Override default ignores of eslint-config-next.
  globalIgnores([
    // Default ignores of eslint-config-next:
    '.next/**',
    'out/**',
    'build/**',
    'next-env.d.ts',
  ]),
  {
    files: ['**/*.{js,jsx,ts,tsx,mjs}'],
    plugins: {
      prettier,
      perfectionist,
    },
    rules: {
      // Prettier rules
      'prettier/prettier': 'error',

      'perfectionist/sort-exports': [
        'error',
        {
          order: 'asc',
          type: 'line-length',
        },
      ],
      'perfectionist/sort-jsx-props': [
        'error',
        {
          order: 'asc',
          type: 'line-length',
        },
      ],
      'perfectionist/sort-union-types': [
        'error',
        {
          order: 'asc',
          type: 'line-length',
        },
      ],
      'perfectionist/sort-named-imports': [
        'error',
        {
          order: 'asc',
          type: 'line-length',
        },
      ],
      'perfectionist/sort-named-exports': [
        'error',
        {
          order: 'asc',
          type: 'line-length',
        },
      ],
      'perfectionist/sort-array-includes': [
        'error',
        {
          order: 'asc',
          type: 'line-length',
        },
      ],
      'perfectionist/sort-objects': [
        'error',
        {
          order: 'asc',
          type: 'line-length',
          partitionByNewLine: true,
        },
      ],
      'perfectionist/sort-interfaces': [
        'error',
        {
          order: 'asc',
          type: 'line-length',
          partitionByNewLine: true,
        },
      ],
      'perfectionist/sort-object-types': [
        'error',
        {
          order: 'asc',
          type: 'line-length',
          partitionByNewLine: true,
        },
      ],
      // Perfectionist sorting rules
      'perfectionist/sort-imports': [
        'error',
        {
          order: 'asc',
          ignoreCase: true,
          type: 'line-length',
          maxLineLength: undefined,
          specialCharacters: 'keep',
          internalPattern: ['^@/.+'],
          fallbackSort: { type: 'unsorted' },
          customGroups: [
            {
              groupName: 'react',
              elementNamePattern: ['^react$', '^react-.+'],
            },
            {
              groupName: 'next',
              elementNamePattern: ['^next$', '^next-.+'],
            },
          ],
          groups: [
            'type',
            'type-import',
            'react',
            'next',
            ['builtin', 'external', 'subpath'],
            'internal',
            ['parent', 'sibling', 'index'],
            'side-effect',
            'side-effect-style',
            'unknown',
          ],
        },
      ],
    },
  },
]);

export default eslintConfig;
