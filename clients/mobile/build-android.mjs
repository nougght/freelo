import { spawnSync } from 'node:child_process';
import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const project = import.meta.dirname;
const android = join(project, 'android');
const windows = process.platform === 'win32';

function run(command, args, cwd) {
  const result = spawnSync(command, args, { cwd, stdio: 'inherit' });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
}

const expo = fileURLToPath(import.meta.resolve('expo/bin/cli'));
run(process.execPath, [
  expo, 'prebuild', '--platform', 'android', '--no-install',
  '--template', 'expo-template-bare-minimum@sdk-56',
], project);

// React Native 0.85's Gradle toolchain resolver still uses an API removed in Gradle 9.
const wrapper = join(android, 'gradle/wrapper/gradle-wrapper.properties');
const wrapperConfig = readFileSync(wrapper, 'utf8');
const compatibleWrapper = wrapperConfig.replace(/gradle-[\d.]+-bin\.zip/, 'gradle-8.14.3-bin.zip');
if (compatibleWrapper !== wrapperConfig) writeFileSync(wrapper, compatibleWrapper);

const args = [':app:assembleRelease', '-PreactNativeArchitectures=arm64-v8a,x86_64'];
if (windows) run('cmd.exe', ['/d', '/c', 'gradlew.bat', ...args], android);
else run('sh', ['./gradlew', ...args], android);

const output = join(project, 'dist');
mkdirSync(output, { recursive: true });
copyFileSync(join(android, 'app/build/outputs/apk/release/app-release.apk'), join(output, 'Freelo.apk'));
console.log(join(output, 'Freelo.apk'));
