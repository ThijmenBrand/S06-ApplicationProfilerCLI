module.exports = {
  platform: "azure",
  onboarding: true,
  endpoint: "https://dev.azure.com/ThijmenBrand/",
  token: "${RENOVATE_TOKEN}",
  "repositories": ["S-A-RB01-CMK Application Profiler/Application-Profiler-CLI"],
  "extends": [
    "config:best-practices"
  ]
};