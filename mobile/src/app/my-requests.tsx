import React, { useState, useEffect, useCallback } from 'react';
import {
  View,
  Text,
  StyleSheet,
  ScrollView,
  TouchableOpacity,
  RefreshControl,
  ActivityIndicator,
} from 'react-native';
import { useRouter } from 'expo-router';
import { Ionicons } from '@expo/vector-icons';
import { colors } from '../constants/theme';
import { Badge, StatusType } from '../components/Badge';
import { attendanceApi } from '../services/api/attendanceApi';
import { useLocale } from '../context/LocaleContext';
import { formatFullDate, formatTime } from '../utils/dateTime';

type TabType = 'All' | 'Pending' | 'Approved' | 'Rejected';

interface CorrectionItemView {
  id: string;
  attendanceRecordId: string;
  rawDate: string;
  date: string;
  type: string;
  sent: string;
  was: string;
  req: string;
  status: string;
  note: string;
}

export default function MyRequestsScreen() {
  const router = useRouter();
  const { messages } = useLocale();
  const t = messages.correction;
  const [tab, setTab] = useState<TabType>('All');
  const [requests, setRequests] = useState<CorrectionItemView[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [refreshing, setRefreshing] = useState<boolean>(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const fetchCorrections = useCallback(async () => {
    setErrorMessage(null);
    try {
      const res = await attendanceApi.listCorrections({ pageSize: 50 });
      const mapped: CorrectionItemView[] = (res?.items ?? []).map((item) => {
        const wasIn = formatTime(item.originalCheckInTime);
        const wasOut = formatTime(item.originalCheckOutTime);
        const reqIn = formatTime(item.requestedCheckInTime);
        const reqOut = formatTime(item.requestedCheckOutTime);

        const reviewerNote = item.reviewerNotes
          ? `${item.status === 'REJECTED' ? t.tabRejected : t.tabApproved}: "${item.reviewerNotes}"`
          : item.status === 'PENDING'
          ? t.waitingReview
          : item.status;

        return {
          id: item.id,
          attendanceRecordId: item.attendanceRecordId,
          rawDate: item.attendanceDate || item.createdAt.slice(0, 10),
          date: formatFullDate(item.attendanceDate || item.createdAt),
          type: t.correctTimes,
          sent: formatFullDate(item.createdAt),
          was: `${wasIn} – ${wasOut}`,
          req: `${reqIn} – ${reqOut}`,
          status: item.status,
          note: reviewerNote,
        };
      });
      setRequests(mapped);
    } catch (err: any) {
      setErrorMessage(err.message || t.loadError);
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, []);

  useEffect(() => {
    fetchCorrections();
  }, [fetchCorrections]);

  const onRefresh = () => {
    setRefreshing(true);
    fetchCorrections();
  };

  const filteredRequests = requests.filter((r) => {
    if (tab === 'All') return true;
    return r.status.toLowerCase() === tab.toLowerCase();
  });

  return (
    <View style={styles.container}>
      {/* Header */}
      <View style={styles.header}>
        <View style={styles.headerLeft}>
          <TouchableOpacity
            style={styles.backButton}
            onPress={() => router.back()}
            activeOpacity={0.7}
          >
            <Ionicons name="chevron-back" size={22} color={colors.primary} />
          </TouchableOpacity>
          <Text style={styles.headerTitle}>{t.myRequestsTitle}</Text>
        </View>

        <TouchableOpacity
          style={styles.addButton}
          activeOpacity={0.8}
          onPress={() => router.push('/correction-request')}
        >
          <Ionicons name="add" size={22} color="#ffffff" />
        </TouchableOpacity>
      </View>

      <ScrollView
        contentContainerStyle={styles.scrollContent}
        showsVerticalScrollIndicator={false}
        refreshControl={
          <RefreshControl refreshing={refreshing} onRefresh={onRefresh} tintColor={colors.primary} />
        }
      >
        {/* Status Filter Tabs */}
        <View style={styles.tabsContainer}>
          {(['All', 'Pending', 'Approved', 'Rejected'] as TabType[]).map((tabKey) => {
            const active = tab === tabKey;
            const tabLabels: Record<TabType, string> = {
              All: t.tabAll,
              Pending: t.tabPending,
              Approved: t.tabApproved,
              Rejected: t.tabRejected,
            };
            return (
              <TouchableOpacity
                key={tabKey}
                style={[styles.tabButton, active && styles.tabButtonActive]}
                onPress={() => setTab(tabKey)}
                activeOpacity={0.8}
              >
                <Text style={[styles.tabText, active && styles.tabTextActive]}>
                  {tabLabels[tabKey]}
                </Text>
              </TouchableOpacity>
            );
          })}
        </View>

        {/* Requests List */}
        {loading ? (
          <ActivityIndicator style={{ marginTop: 32 }} color={colors.primary} />
        ) : errorMessage ? (
          <View style={styles.card}>
            <Text style={[styles.noteText, { color: colors.status.absentText }]}>
              {errorMessage}
            </Text>
          </View>
        ) : filteredRequests.length === 0 ? (
          <View style={styles.card}>
            <Text style={styles.cardDate}>{t.emptyTitle}</Text>
            <Text style={styles.noteText}>
              {t.emptyBody}
            </Text>
          </View>
        ) : (
        <View style={styles.list}>
          {filteredRequests.map((req) => {
            const isRejected = req.status === 'REJECTED';
            return (
              <View key={req.id} style={styles.card}>
                <View style={styles.cardTop}>
                  <View>
                    <Text style={styles.cardDate}>{req.date}</Text>
                    <Text style={styles.cardMeta}>
                      {req.type} · {t.sentPrefix} {req.sent}
                    </Text>
                  </View>
                  <Badge status={req.status as StatusType} />
                </View>

                {/* Was vs Requested */}
                <View style={styles.compareGrid}>
                  <View style={styles.compareBox}>
                    <Text style={styles.compareLabel}>{t.recordedLabel}</Text>
                    <Text style={styles.compareValue}>{req.was}</Text>
                  </View>
                  <View style={styles.compareBox}>
                    <Text style={styles.compareLabel}>{t.requestedLabel}</Text>
                    <Text style={styles.compareValue}>{req.req}</Text>
                  </View>
                </View>

                {/* Note */}
                <Text
                  style={[
                    styles.noteText,
                    isRejected ? { color: colors.status.absentText } : { color: colors.textSecondary },
                  ]}
                >
                  {req.note}
                </Text>

                {/* Rejected Action */}
                {isRejected && (
                  <TouchableOpacity
                    style={styles.resubmitButton}
                    activeOpacity={0.8}
                    onPress={() =>
                      router.push({
                        pathname: '/correction-request',
                        params: {
                          type: 'corr',
                          date: req.rawDate,
                          attendanceRecordId: req.attendanceRecordId,
                          recordedTimes: req.was,
                        },
                      })
                    }
                  >
                    <Text style={styles.resubmitButtonText}>{t.editAndResubmit}</Text>
                  </TouchableOpacity>
                )}
              </View>
            );
          })}
        </View>
        )}
      </ScrollView>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: colors.bg,
  },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingTop: 48,
    paddingHorizontal: 12,
    paddingBottom: 8,
  },
  headerLeft: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
  },
  backButton: {
    width: 44,
    height: 44,
    borderRadius: 12,
    alignItems: 'center',
    justifyContent: 'center',
  },
  headerTitle: {
    fontSize: 18,
    fontWeight: '600',
    color: colors.primary,
  },
  addButton: {
    width: 44,
    height: 44,
    borderRadius: 12,
    backgroundColor: colors.secondary,
    alignItems: 'center',
    justifyContent: 'center',
  },
  scrollContent: {
    paddingHorizontal: 20,
    paddingBottom: 24,
    gap: 14,
  },
  tabsContainer: {
    flexDirection: 'row',
    backgroundColor: '#E4E9F3',
    borderRadius: 14,
    padding: 4,
    gap: 4,
  },
  tabButton: {
    flex: 1,
    minHeight: 40,
    borderRadius: 10,
    alignItems: 'center',
    justifyContent: 'center',
  },
  tabButtonActive: {
    backgroundColor: '#ffffff',
  },
  tabText: {
    fontSize: 12,
    fontWeight: '600',
    color: colors.textSecondary,
  },
  tabTextActive: {
    color: colors.primary,
  },
  list: {
    gap: 10,
  },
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
  cardTop: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'flex-start',
  },
  cardDate: {
    fontSize: 15,
    fontWeight: '600',
    color: colors.textPrimary,
  },
  cardMeta: {
    fontSize: 12,
    color: colors.textSecondary,
    marginTop: 2,
  },
  compareGrid: {
    flexDirection: 'row',
    gap: 8,
  },
  compareBox: {
    flex: 1,
    paddingVertical: 8,
    paddingHorizontal: 10,
    borderRadius: 10,
    backgroundColor: colors.bg,
    gap: 2,
  },
  compareLabel: {
    fontSize: 11,
    color: colors.textSecondary,
  },
  compareValue: {
    fontSize: 12,
    fontWeight: '600',
    color: colors.textPrimary,
  },
  noteText: {
    fontSize: 12,
    lineHeight: 18,
  },
  resubmitButton: {
    height: 44,
    borderRadius: 12,
    borderWidth: 1.5,
    borderColor: colors.secondary,
    alignItems: 'center',
    justifyContent: 'center',
    marginTop: 4,
  },
  resubmitButtonText: {
    fontSize: 14,
    fontWeight: '600',
    color: colors.accent,
  },
});
