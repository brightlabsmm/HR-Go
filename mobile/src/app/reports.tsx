import React, { useCallback, useEffect, useState } from 'react';
import {
  ActivityIndicator,
  RefreshControl,
  ScrollView,
  StyleSheet,
  Text,
  TouchableOpacity,
  View,
} from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Ionicons } from '@expo/vector-icons';
import { colors } from '../constants/theme';
import { useLocale } from '../context/LocaleContext';
import { hubApi, MobileReportSummaryResponse } from '../services/api/hubApi';

export default function MobileReportsScreen() {
  const router = useRouter();
  const { messages } = useLocale();
  const t = messages.reports;

  const currentYear = new Date().getFullYear();
  const [selectedYear, setSelectedYear] = useState<number>(currentYear);
  const [summary, setSummary] = useState<MobileReportSummaryResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [refreshing, setRefreshing] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);

  const loadSummary = useCallback(async () => {
    setError(null);
    try {
      const res = await hubApi.getReportSummary({ year: selectedYear });
      setSummary(res);
    } catch (err: any) {
      setError(err?.message || t.loadError);
    } finally {
      setLoading(false);
    }
  }, [selectedYear, t.loadError]);

  useEffect(() => {
    setLoading(true);
    void loadSummary();
  }, [loadSummary]);

  const onRefresh = async () => {
    setRefreshing(true);
    await loadSummary();
    setRefreshing(false);
  };

  const workedHrs = Math.round(((summary?.attendance?.totalWorkedMinutes ?? 0) / 60) * 10) / 10;
  const otHours = Math.round(((summary?.overtime?.totalApprovedMinutes ?? 0) / 60) * 10) / 10;

  return (
    <SafeAreaView style={styles.container} edges={['top']}>
      <View style={styles.header}>
        <TouchableOpacity style={styles.backButton} onPress={() => router.back()}>
          <Ionicons name="arrow-back" size={22} color={colors.textPrimary} />
        </TouchableOpacity>
        <View style={styles.headerTextWrap}>
          <Text style={styles.headerTitle}>{t.title}</Text>
          <Text style={styles.headerSub}>{t.subtitle}</Text>
        </View>
      </View>

      <ScrollView
        contentContainerStyle={styles.content}
        refreshControl={
          <RefreshControl refreshing={refreshing} onRefresh={onRefresh} tintColor={colors.primary} />
        }
      >
        <View style={styles.yearRow}>
          {[currentYear - 1, currentYear].map((yr) => (
            <TouchableOpacity
              key={yr}
              style={[styles.yearPill, selectedYear === yr && styles.yearPillActive]}
              onPress={() => setSelectedYear(yr)}
            >
              <Text style={[styles.yearText, selectedYear === yr && styles.yearTextActive]}>
                {t.yearLabel}: {yr}
              </Text>
            </TouchableOpacity>
          ))}
        </View>

        {loading ? (
          <View style={styles.centerBox}>
            <ActivityIndicator size="large" color={colors.primary} />
          </View>
        ) : error ? (
          <View style={styles.errorCard}>
            <Text style={styles.errorText}>{error}</Text>
          </View>
        ) : (
          <>
            <View style={styles.card}>
              <Text style={styles.cardHeading}>{t.attendanceHeading}</Text>
              <View style={styles.statsRow}>
                <View style={styles.statBox}>
                  <Text style={styles.statValue}>{summary?.attendance?.totalDays ?? 0}</Text>
                  <Text style={styles.statLabel}>{t.totalDays}</Text>
                </View>
                <View style={styles.statBox}>
                  <Text style={[styles.statValue, { color: colors.status.presentText }]}>
                    {summary?.attendance?.presentDays ?? 0}
                  </Text>
                  <Text style={styles.statLabel}>{t.presentDays}</Text>
                </View>
                <View style={styles.statBox}>
                  <Text style={[styles.statValue, { color: '#D97706' }]}>
                    {summary?.attendance?.lateDays ?? 0}
                  </Text>
                  <Text style={styles.statLabel}>{t.lateDays}</Text>
                </View>
                <View style={styles.statBox}>
                  <Text style={[styles.statValue, { color: colors.error }]}>
                    {summary?.attendance?.absentDays ?? 0}
                  </Text>
                  <Text style={styles.statLabel}>{t.absentDays}</Text>
                </View>
              </View>
              <View style={styles.metaRow}>
                <Text style={styles.metaLabel}>{t.workedHours}</Text>
                <Text style={styles.metaValue}>{workedHrs} hrs</Text>
              </View>
              <View style={[styles.metaRow, { borderBottomWidth: 0 }]}>
                <Text style={styles.metaLabel}>{t.lateMinutes}</Text>
                <Text style={styles.metaValue}>{summary?.attendance?.totalLateMinutes ?? 0} min</Text>
              </View>
            </View>

            <View style={styles.card}>
              <Text style={styles.cardHeading}>{t.overtimeHeading}</Text>
              <View style={styles.metaRow}>
                <Text style={styles.metaLabel}>{t.otRequests}</Text>
                <Text style={styles.metaValue}>{summary?.overtime?.requestCount ?? 0}</Text>
              </View>
              <View style={styles.metaRow}>
                <Text style={styles.metaLabel}>{t.otApproved}</Text>
                <Text style={styles.metaValue}>{summary?.overtime?.approvedRequests ?? 0}</Text>
              </View>
              <View style={[styles.metaRow, { borderBottomWidth: 0 }]}>
                <Text style={styles.metaLabel}>{t.otMinutes}</Text>
                <Text style={styles.metaValue}>
                  {summary?.overtime?.totalApprovedMinutes ?? 0} min ({otHours} hrs)
                </Text>
              </View>
            </View>

            <View style={styles.card}>
              <Text style={styles.cardHeading}>{t.leaveHeading}</Text>
              {(summary?.leaveBalances ?? []).length === 0 ? (
                <Text style={styles.emptyText}>{t.noLeaveBalances}</Text>
              ) : (
                summary?.leaveBalances.map((item, idx) => (
                  <View key={item.leaveTypeId || idx} style={styles.leaveItem}>
                    <View style={styles.leaveTop}>
                      <Text style={styles.leaveName}>
                        {item.leaveTypeName || item.leaveTypeCode || 'Leave'}
                      </Text>
                      <Text style={styles.leaveRemaining}>
                        {t.remaining}: {item.remainingDays ?? 0}
                      </Text>
                    </View>
                    <Text style={styles.leaveSub}>
                      {t.allocated}: {item.allocatedDays ?? 0} · {t.used}: {item.usedDays ?? 0} ·{' '}
                      {t.pending}: {item.pendingDays ?? 0}
                    </Text>
                  </View>
                ))
              )}
            </View>
          </>
        )}
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: colors.bg },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
    paddingHorizontal: 16,
    paddingVertical: 14,
    backgroundColor: '#ffffff',
    borderBottomWidth: 1,
    borderBottomColor: '#E5EAF2',
  },
  backButton: {
    width: 36,
    height: 36,
    borderRadius: 10,
    backgroundColor: '#F3F6FB',
    alignItems: 'center',
    justifyContent: 'center',
  },
  headerTextWrap: { flex: 1 },
  headerTitle: { fontSize: 17, fontWeight: '700', color: colors.textPrimary },
  headerSub: { fontSize: 12, color: colors.textSecondary, marginTop: 1 },
  content: { padding: 16, gap: 14, paddingBottom: 32 },
  yearRow: { flexDirection: 'row', gap: 10 },
  yearPill: {
    paddingVertical: 7,
    paddingHorizontal: 14,
    borderRadius: 999,
    backgroundColor: '#ffffff',
    borderWidth: 1,
    borderColor: '#DCE3F0',
  },
  yearPillActive: { backgroundColor: colors.primary, borderColor: colors.primary },
  yearText: { fontSize: 13, fontWeight: '600', color: colors.textSecondary },
  yearTextActive: { color: '#ffffff' },
  centerBox: { paddingVertical: 40, alignItems: 'center' },
  errorCard: {
    backgroundColor: '#FEF2F2',
    borderRadius: 14,
    padding: 14,
    borderWidth: 1,
    borderColor: '#FECACA',
  },
  errorText: { fontSize: 13, color: '#B91C1C' },
  card: {
    backgroundColor: '#ffffff',
    borderRadius: 18,
    padding: 16,
    gap: 10,
    shadowColor: '#000',
    shadowOpacity: 0.03,
    shadowRadius: 4,
    shadowOffset: { width: 0, height: 1 },
    elevation: 1,
  },
  cardHeading: { fontSize: 14, fontWeight: '700', color: colors.primary },
  statsRow: { flexDirection: 'row', gap: 8 },
  statBox: {
    flex: 1,
    backgroundColor: '#F6F9FC',
    borderRadius: 12,
    paddingVertical: 10,
    alignItems: 'center',
    gap: 2,
  },
  statValue: { fontSize: 18, fontWeight: '800', color: colors.textPrimary },
  statLabel: { fontSize: 11, color: colors.textSecondary, textAlign: 'center' },
  metaRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    paddingVertical: 8,
    borderBottomWidth: 1,
    borderBottomColor: '#EEF1F7',
  },
  metaLabel: { fontSize: 13, color: colors.textSecondary },
  metaValue: { fontSize: 13, fontWeight: '600', color: colors.textPrimary },
  emptyText: { fontSize: 13, color: colors.textSecondary },
  leaveItem: {
    paddingVertical: 8,
    borderBottomWidth: 1,
    borderBottomColor: '#EEF1F7',
    gap: 3,
  },
  leaveTop: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
  leaveName: { fontSize: 14, fontWeight: '600', color: colors.textPrimary },
  leaveRemaining: { fontSize: 13, fontWeight: '700', color: colors.primary },
  leaveSub: { fontSize: 12, color: colors.textSecondary },
});
