const { getDefaultConfig } = require('expo/metro-config');

const config = getDefaultConfig(__dirname);
const appOrigin = require.resolve('./index.ts');

// The web workspace uses a different React version from this Expo SDK.
config.resolver.resolveRequest = (context, name, platform) => {
  const originModulePath = name === 'react' || name.startsWith('react/')
    ? appOrigin
    : context.originModulePath;
  return context.resolveRequest({ ...context, originModulePath }, name, platform);
};

module.exports = config;
