import type { ReactNode } from 'react';
import { ActivityIndicator, Pressable, StyleSheet, Text, TextInput, View, type TextInputProps } from 'react-native';

export const colors = {
  background: '#f4f6f7', surface: '#ffffff', text: '#14282d', muted: '#4d6268',
  primary: '#1f5663', border: '#cbd6d9', danger: '#a72721',
};

export function Action({ label, onPress, disabled = false, secondary = false }: {
  label: string; onPress: () => void; disabled?: boolean; secondary?: boolean;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled }}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [styles.action, secondary && styles.secondary, (disabled || pressed) && styles.dimmed]}
    >
      <Text style={[styles.actionText, secondary && styles.secondaryText]}>{label}</Text>
    </Pressable>
  );
}

export function Field({ label, ...props }: TextInputProps & { label: string }) {
  return <View style={styles.group}><Text style={styles.text}>{label}</Text><TextInput
    {...props} accessibilityLabel={label} placeholderTextColor={colors.muted}
    style={[styles.input, props.multiline && styles.multiline, props.style]}
  /></View>;
}

export function Block({ children }: { children: ReactNode }) {
  return <View style={styles.block}>{children}</View>;
}

export function Message({ children, error = false }: { children: ReactNode; error?: boolean }) {
  return <Text accessibilityRole={error ? 'alert' : undefined} style={error ? styles.error : styles.muted}>{children}</Text>;
}

export function Loading() {
  return <ActivityIndicator accessibilityLabel="Загрузка" color={colors.primary} />;
}

export const styles = StyleSheet.create({
  root: { flex: 1, backgroundColor: colors.background },
  body: { padding: 18, gap: 14, paddingBottom: 36 },
  heading: { color: colors.text, fontSize: 28, fontWeight: '700' },
  title: { color: colors.text, fontSize: 18, fontWeight: '700' },
  text: { color: colors.text, fontSize: 15 },
  muted: { color: colors.muted, fontSize: 14 },
  error: { color: colors.danger, fontSize: 14 },
  group: { gap: 6 },
  row: { flexDirection: 'row', flexWrap: 'wrap', gap: 8, alignItems: 'center' },
  block: { gap: 10, padding: 14, borderRadius: 10, backgroundColor: colors.surface, borderWidth: 1, borderColor: colors.border },
  action: { backgroundColor: colors.primary, borderRadius: 8, paddingHorizontal: 13, minHeight: 44, justifyContent: 'center' },
  actionText: { color: '#ffffff', fontWeight: '600', textAlign: 'center' },
  secondary: { backgroundColor: colors.surface, borderColor: colors.border, borderWidth: 1 },
  secondaryText: { color: colors.primary },
  dimmed: { opacity: 0.6 },
  input: { minHeight: 46, borderColor: colors.border, borderWidth: 1, borderRadius: 8, paddingHorizontal: 10, color: colors.text, backgroundColor: colors.surface },
  multiline: { minHeight: 82, textAlignVertical: 'top', paddingTop: 10 },
});
