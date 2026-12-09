import eslint from '@antfu/eslint-config'

export default eslint(
  {
    typescript: true,
    svelte: true,
    formatters: true,
    ignores: [
      '**/dist/**',
      'sdks/js/browser/.size/**',
      '**/*.generated.ts',
      'ui/build/**',
      'ui/.svelte-kit/**',
      'ui/headless/**',
      'docs/**',
      'o11y_data/**',
    ],
  },
  {
    files: ['DESIGN.md'],
    rules: {
      'markdown/no-reversed-media-syntax': 'off',
    },
  },
)
