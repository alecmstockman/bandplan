import { StyleSheet, Text, View } from 'react-native';

import { BandPlanColors as colors } from '@/constants/theme';

export function BandPlanHeader({ bandName }: { bandName: string }) {
  return (
    <View style={styles.header}>
      <Text accessibilityRole="header" style={styles.wordmark}>
        Band<Text style={styles.accent}>Plan</Text>
      </Text>
      <Text style={styles.bandName}>{bandName}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  header: {
    alignItems: 'center',
    gap: 2,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderColor: colors.border,
    paddingHorizontal: 16,
    paddingVertical: 12,
  },
  wordmark: {
    color: colors.textPrimary,
    fontSize: 28,
    fontWeight: '800',
  },
  accent: {
    color: colors.primaryLink,
  },
  bandName: {
    color: colors.textMuted,
    fontSize: 14,
  },
});
