import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'
import { createMinecraftIconsPlugin } from './scripts/minecraftIconsPlugin.ts'

export default defineConfig({
  plugins: [react(), createMinecraftIconsPlugin()],
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
  test: {
    environment: 'node',
    setupFiles: ['./src/test/setup.ts'],
    clearMocks: true,
    restoreMocks: true,
  },
})
