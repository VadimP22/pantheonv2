import babel from '@rolldown/plugin-babel'
import react, { reactCompilerPreset } from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'
import { createMinecraftIconsPlugin } from './scripts/minecraftIconsPlugin.ts'

export default defineConfig({
  plugins: [react(), babel({ presets: [reactCompilerPreset()] }), createMinecraftIconsPlugin()],
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
  test: {
    environment: 'node',
    clearMocks: true,
    restoreMocks: true,
  },
})
