import React, { useEffect, useState } from 'react';
import {
  View,
  Text,
  StyleSheet,
  ScrollView,
  TouchableOpacity,
  TextInput,
  Alert,
  ActivityIndicator,
} from 'react-native';
import { useRouter } from 'expo-router';
import { Ionicons } from '@expo/vector-icons';
import { colors } from '../constants/theme';
import {
  MobileOvertimeCategory,
  overtimeApi,
} from '../services/api/overtimeApi';
import { useLocale } from '../context/LocaleContext';

function todayYMD(): string {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

function calcDurationMinutes(start: string, end: string): number {
  const m1 = /^([01]\d|2[0-3]):([0-5]\d)$/.exec(start.trim());
  const m2 = /^([01]\d|2[0-3]):([0-5]\d)$/.exec(end.trim());
  if (!m1 || !m2) return 0;
  let diff = (Number(m2[1]) * 60 + Number(m2[2])) - (Number(m1[1]) * 60 + Number(m1[2]));
  if (diff <= 0) diff += 24 * 60;
  return diff;
}

export default function NewOvertimeScreen() {
  const router = useRouter();
  const { messages } = useLocale();
  const t = messages.overtime;

  const [categories, setCategories] = useState<MobileOvertimeCategory[]>([]);
  const [selectedCategoryId, setSelectedCategoryId] = useState<string>('');
  const [date, setDate] = useState<string>(todayYMD);
  const [startTime, setStartTime] = useState('17:30');
  const [endTime, setEndTime] = useState('20:00');
  const [reason, setReason] = useState('');
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [sent, setSent] = useState(false);

  useEffect(() => {
    void (async () => {
      try {
        const list = await overtimeApi.listCategories();
        setCategories(list);
        if (list.length > 0) {
          setSelectedCategoryId(list[0].id);
        }
      } catch (err: any) {
        Alert.alert(t.loadFailed, err?.message || t.loadCategoriesError);
      } finally {
        setLoading(false);
      }
    })();
  }, []);

  const durationMins = calcDurationMinutes(startTime, endTime);
  const durationLabel =
    durationMins > 0
      ? `${Math.floor(durationMins / 60)}h ${durationMins % 60}m`
      : '—';

  const handleSubmit = async () => {
    if (!selectedCategoryId) {
      Alert.alert(t.categoryRequiredTitle, t.categoryRequiredBody);
      return;
    }
    if (durationMins <= 0) {
      Alert.alert(t.invalidTimesTitle, t.invalidTimesBody);
      return;
    }
    if (!reason.trim()) {
      Alert.alert(t.reasonRequiredTitle, t.reasonRequiredBody);
      return;
    }

    setSubmitting(true);
    try {
      await overtimeApi.submitRequest({
        overtimeCategoryId: selectedCategoryId,
        workDate: date.trim(),
        startTime: startTime.trim(),
        endTime: endTime.trim(),
        reason: reason.trim(),
      });
      setSent(true);
    } catch (err: any) {
      Alert.alert(t.submissionFailedTitle, err?.message || t.submissionFailedBody);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <View style={styles.container}>
      {/* Header */}
      <View style={styles.header}>
        <TouchableOpacity
          style={styles.backButton}
          onPress={() => router.back()}
          activeOpacity={0.7}
        >
          <Ionicons name="chevron-back" size={22} color={colors.primary} />
        </TouchableOpacity>
        <Text style={styles.headerTitle}>{t.newTitle}</Text>
      </View>

      {!sent ? (
        <ScrollView
          contentContainerStyle={styles.scrollContent}
          showsVerticalScrollIndicator={false}
          keyboardShouldPersistTaps="handled"
        >
          {/* Overtime Category Radio Cards */}
          <View style={styles.section}>
            <Text style={styles.sectionLabel}>{t.categoryLabel}</Text>
            {loading ? (
              <ActivityIndicator color={colors.primary} />
            ) : categories.length === 0 ? (
              <Text style={styles.categoryHint}>{t.noCategories}</Text>
            ) : (
              <View style={styles.categoryList}>
                {categories.map((c) => {
                  const active = selectedCategoryId === c.id;
                  return (
                    <TouchableOpacity
                      key={c.id}
                      style={[
                        styles.categoryCard,
                        active && styles.categoryCardActive,
                      ]}
                      onPress={() => setSelectedCategoryId(c.id)}
                      activeOpacity={0.8}
                    >
                      <View style={styles.radioRow}>
                        <View
                          style={[
                            styles.radioOuter,
                            active && styles.radioOuterActive,
                          ]}
                        >
                          {active && <View style={styles.radioInner} />}
                        </View>
                        <View style={styles.categoryInfo}>
                          <Text style={styles.categoryTitle}>{c.name}</Text>
                          <Text style={styles.categoryHint}>
                            {c.description || `${c.rateMultiplier}${t.rateSuffix}`}
                          </Text>
                        </View>
                      </View>
                    </TouchableOpacity>
                  );
                })}
              </View>
            )}
          </View>

          {/* Date Input */}
          <View style={styles.fieldGroup}>
            <Text style={styles.fieldLabel}>{t.dateLabel}</Text>
            <TextInput
              style={styles.input}
              value={date}
              onChangeText={setDate}
              placeholder="YYYY-MM-DD"
              placeholderTextColor={colors.textMuted}
            />
          </View>

          {/* Start and End Times */}
          <View style={styles.rowInputs}>
            <View style={[styles.fieldGroup, { flex: 1 }]}>
              <Text style={styles.fieldLabel}>{t.startTimeLabel}</Text>
              <TextInput
                style={styles.input}
                value={startTime}
                onChangeText={setStartTime}
                placeholder="HH:MM"
                placeholderTextColor={colors.textMuted}
              />
            </View>

            <View style={[styles.fieldGroup, { flex: 1 }]}>
              <Text style={styles.fieldLabel}>{t.endTimeLabel}</Text>
              <TextInput
                style={styles.input}
                value={endTime}
                onChangeText={setEndTime}
                placeholder="HH:MM"
                placeholderTextColor={colors.textMuted}
              />
            </View>
          </View>

          {/* Calculated Duration Strip */}
          <View style={styles.durationStrip}>
            <Ionicons name="time-outline" size={18} color={colors.primary} />
            <Text style={styles.durationLabel}>{t.calculatedDuration}</Text>
            <Text style={styles.durationValue}>{durationLabel}</Text>
          </View>

          {/* Reason Field */}
          <View style={styles.fieldGroup}>
            <View style={styles.labelRow}>
              <Text style={styles.fieldLabel}>{t.reasonLabel}</Text>
              <Text style={styles.requiredAsterisk}>*</Text>
            </View>
            <TextInput
              style={styles.textArea}
              value={reason}
              onChangeText={setReason}
              placeholder={t.reasonPlaceholder}
              placeholderTextColor={colors.textMuted}
              multiline
              numberOfLines={3}
              textAlignVertical="top"
            />
          </View>

          {/* Submit Button */}
          <TouchableOpacity
            style={[styles.submitButton, submitting && { opacity: 0.7 }]}
            activeOpacity={0.8}
            disabled={submitting}
            onPress={() => void handleSubmit()}
          >
            {submitting ? (
              <ActivityIndicator color="#ffffff" />
            ) : (
              <Text style={styles.submitButtonText}>{t.submitButton}</Text>
            )}
          </TouchableOpacity>
        </ScrollView>
      ) : (
        /* Sent Confirmation Screen */
        <View style={styles.successContainer}>
          <View style={styles.successIconCircle}>
            <Ionicons name="checkmark" size={44} color="#12805C" />
          </View>
          <Text style={styles.successTitle}>{t.sentTitle}</Text>
          <Text style={styles.successSubtitle}>
            {durationLabel} · {date}
          </Text>

          <TouchableOpacity
            style={styles.viewRequestsButton}
            activeOpacity={0.8}
            onPress={() => router.replace('/overtime')}
          >
            <Text style={styles.viewRequestsButtonText}>{t.viewOvertimeRequests}</Text>
          </TouchableOpacity>

          <TouchableOpacity
            style={styles.backHomeLink}
            activeOpacity={0.7}
            onPress={() => router.replace('/(tabs)')}
          >
            <Text style={styles.backHomeText}>{t.backToHome}</Text>
          </TouchableOpacity>
        </View>
      )}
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
    gap: 8,
    paddingTop: 48,
    paddingHorizontal: 12,
    paddingBottom: 8,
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
  scrollContent: {
    paddingHorizontal: 20,
    paddingBottom: 24,
    gap: 14,
  },
  section: {
    gap: 8,
  },
  sectionLabel: {
    fontSize: 13,
    fontWeight: '500',
    color: '#34405E',
  },
  categoryList: {
    gap: 8,
  },
  categoryCard: {
    borderWidth: 1.5,
    borderColor: colors.border,
    borderRadius: 14,
    backgroundColor: '#ffffff',
    padding: 14,
  },
  categoryCardActive: {
    borderColor: colors.secondary,
    backgroundColor: '#F4F9FF',
  },
  radioRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
  },
  radioOuter: {
    width: 20,
    height: 20,
    borderRadius: 10,
    borderWidth: 2,
    borderColor: colors.border,
    alignItems: 'center',
    justifyContent: 'center',
  },
  radioOuterActive: {
    borderColor: colors.secondary,
  },
  radioInner: {
    width: 10,
    height: 10,
    borderRadius: 5,
    backgroundColor: colors.secondary,
  },
  categoryInfo: {
    flex: 1,
  },
  categoryTitle: {
    fontSize: 14,
    fontWeight: '600',
    color: colors.textPrimary,
  },
  categoryHint: {
    fontSize: 12,
    color: colors.textSecondary,
    marginTop: 2,
  },
  fieldGroup: {
    gap: 6,
  },
  labelRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 4,
  },
  fieldLabel: {
    fontSize: 13,
    fontWeight: '500',
    color: '#34405E',
  },
  requiredAsterisk: {
    color: colors.error,
    fontSize: 13,
    fontWeight: '600',
  },
  input: {
    height: 50,
    borderWidth: 1.5,
    borderColor: colors.border,
    borderRadius: 14,
    backgroundColor: '#ffffff',
    paddingHorizontal: 14,
    fontSize: 15,
    color: colors.textPrimary,
  },
  rowInputs: {
    flexDirection: 'row',
    gap: 10,
  },
  durationStrip: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    paddingVertical: 12,
    paddingHorizontal: 14,
    borderRadius: 14,
    backgroundColor: colors.accentLight,
  },
  durationLabel: {
    fontSize: 13,
    color: colors.primary,
  },
  durationValue: {
    fontSize: 14,
    fontWeight: '700',
    color: colors.primary,
  },
  textArea: {
    minHeight: 80,
    borderWidth: 1.5,
    borderColor: colors.border,
    borderRadius: 14,
    backgroundColor: '#ffffff',
    paddingHorizontal: 14,
    paddingTop: 12,
    paddingBottom: 12,
    fontSize: 14,
    color: colors.textPrimary,
    lineHeight: 20,
  },
  submitButton: {
    height: 54,
    borderRadius: 14,
    backgroundColor: colors.secondary,
    alignItems: 'center',
    justifyContent: 'center',
    marginTop: 10,
  },
  submitButtonText: {
    fontSize: 16,
    fontWeight: '600',
    color: '#ffffff',
  },
  successContainer: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: 32,
    gap: 14,
  },
  successIconCircle: {
    width: 88,
    height: 88,
    borderRadius: 44,
    backgroundColor: '#E3F5EC',
    alignItems: 'center',
    justifyContent: 'center',
  },
  successTitle: {
    fontSize: 20,
    fontWeight: '700',
    color: colors.primary,
    textAlign: 'center',
  },
  successSubtitle: {
    fontSize: 14,
    color: colors.textSecondary,
    textAlign: 'center',
    lineHeight: 20,
  },
  viewRequestsButton: {
    width: '100%',
    height: 52,
    borderRadius: 14,
    backgroundColor: colors.secondary,
    alignItems: 'center',
    justifyContent: 'center',
    marginTop: 10,
  },
  viewRequestsButtonText: {
    fontSize: 15,
    fontWeight: '600',
    color: '#ffffff',
  },
  backHomeLink: {
    minHeight: 44,
    alignItems: 'center',
    justifyContent: 'center',
  },
  backHomeText: {
    fontSize: 14,
    fontWeight: '500',
    color: colors.primary,
  },
});
