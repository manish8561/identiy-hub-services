/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./src/**/*.{html,ts}",
    "./projects/**/*.{html,ts}"
  ],
  theme: {
    extend: {
      colors: {
        brand: {
          DEFAULT: "#dd0031",
          dark: "#b00027",
          light: "#fff1f3",
        },
      },
    },
  },
  plugins: [],
  corePlugins: {
    preflight: true,
  }
} 