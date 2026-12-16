import React, { useCallback, useEffect, useState } from 'react';
import {
  ActivityIndicator,
  Alert,
  RefreshControl,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Ionicons } from '@expo/vector-icons';
import { Badge, StatusType } from '../components/Badge';
import { colors } from '../constants/theme';
import { useLocale } from '../context/LocaleContext';
import { hubApi, MobileExitRecord } from '../services/api/hubApi';
import { formatShortDate } from '../utils/dateTime';

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

export default function MobileExitScreen() {
  const router = useRouter();
  const { messages } = useLocale();
  const t = messages.exit;

  const [exits, setExits] = useState<MobileExitRecord[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [refreshing, setRefreshing] = useState<boolean>(false);
  const [submitting, setSubmitting] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);

  const [effectiveDate, setEffectiveDate] = useState<string>('');
  const [reason, setReason] = useState<string>('');

  const loadExits = useCallback(async () => {
    setError(null);
    try {
      const res = await hubApi.listOwnExits({ page: 1, pageSize: 20 });
      setExits(res?.items ?? []);
    } catch (err: any) {
      setError(err?.message || t.loadError);
    } finally {
      setLoading(false);
    }
  }, [t.loadError]);

  useEffect(() => {
    void loadExits();
  }, [loadExits]);

  const onRefresh = async () => {
    setRefreshing(true);
    await loadExits();
    setRefreshing(false);
  };

  const handleSubmit = () => {
    const trimmedDate = effectiveDate.trim();
    const trimmedReason = reason.trim();
    if (!DATE_RE.test(trimmedDate)) {
      Alert.alert(t.title, t.invalidDate);
      return;
    }
    if (!trimmedReason) {
      Alert.alert(t.title, t.missingReason);
      return;
    }

    Alert.alert(t.confirmTitle, t.confirmBody, [
      { text: t.cancel, style: 'cancel' },
      {
        text: t.confirm,
        style: 'destructive',
        onPress: async () => {
          setSubmitting(true);
          try {
            await hubApi.submitResignation({
              effectiveDate: trimmedDate,
              reason: trimmedReason,
            });
            setEffectiveDate('');
            setReason('');
            await loadExits();
            Alert.alert(t.successTitle, t.successBody);
          } catch (err: any) {
            Alert.alert(t.title, err?.message || t.loadError);
          } finally {
            setSubmitting(false);
          }
        },
      },
    ]);
  };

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
        <View style={styles.card}>
          <Text style={styles.cardHeading}>{t.formHeading}</Text>

          <Text style={styles.inputLabel}>{t.effectiveDate}</Text>
          <TextInput
            style={styles.input}
            value={effectiveDate}
            onChangeText={setEffectiveDate}
            placeholder="2026-12-31"
            placeholderTextColor="#9CA3AF"
            autoCapitalize="none"
          />

          <Text style={styles.inputLabel}>{t.reason}</Text>
          <TextInput
            style={[styles.input, styles.textArea]}
            value={reason}
            onChangeText={setReason}
            placeholder={t.reasonPlaceholder}
            placeholderTextColor="#9CA3AF"
            multiline
            numberOfLines={3}
            textAlignVertical="top"
          />

          <TouchableOpacity
            style={[styles.submitButton, submitting && styles.submitDisabled]}
            onPress={handleSubmit}
            disabled={submitting}
          >
            {submitting ? (
              <ActivityIndicator color="#ffffff" />
            ) : (
              <Text style={styles.submitText}>{t.submit}</Text>
            )}
          </TouchableOpacity>
        </View>

        <View style={styles.card}>
          <Text style={styles.cardHeading}>{t.historyHeading}</Text>
          {loading ? (
            <ActivityIndicator size="small" color={colors.primary} />
          ) : error ? (
            <Text style={styles.errorText}>{error}</Text>
          ) : exits.length === 0 ? (
            <Text style={styles.emptyText}>{t.emptyHistory}</Text>
          ) : (
            exits.map((item) => (
              <View key={item.id} style={styles.exitItem}>
                <View style={styles.exitTop}>
                  <Text style={styles.exitType}>{item.exitType}</Text>
                  <Badge status={(item.decisionStatus || 'PENDING') as StatusType} />
                </View>
                <Text style={styles.exitMeta}>
                  {t.effective}: {formatShortDate(item.effectiveDate)} · {t.recorded}:{' '}
                  {formatShortDate(item.recordedAt)}
                </Text>
                {item.reason ? <Text style={styles.exitReason}>{item.reason}</Text> : null}
              </View>
            ))
          )}
        </View>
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
  inputLabel: { fontSize: 12, fontWeight: '600', color: colors.textSecondary },
  input: {
    borderWidth: 1,
    borderColor: '#DCE3F0',
    borderRadius: 12,
    paddingHorizontal: 12,
    paddingVertical: 10,
    fontSize: 14,
    color: colors.textPrimary,
    backgroundColor: '#FAFBFD',
  },
  textArea: { minHeight: 84 },
  submitButton: {
    marginTop: 4,
    backgroundColor: '#B91C1C',
    borderRadius: 12,
    height: 46,
    alignItems: 'center',
    justifyContent: 'center',
  },
  submitDisabled: { opacity: 0.65 },
  submitText: { color: '#ffffff', fontSize: 14, fontWeight: '700' },
  errorText: { fontSize: 13, color: '#B91C1C' },
  emptyText: { fontSize: 13, color: colors.textSecondary },
  exitItem: {
    paddingVertical: 10,
    borderBottomWidth: 1,
    borderBottomColor: '#EEF1F7',
    gap: 4,
  },
  exitTop: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
  exitType: { fontSize: 14, fontWeight: '700', color: colors.textPrimary },
  exitMeta: { fontSize: 12, color: colors.textSecondary },
  exitReason: { fontSize: 13, color: colors.textPrimary, marginTop: 2 },
});
