import React, { useEffect, useState } from 'react';
import {
  View,
  Text,
  StyleSheet,
  ScrollView,
  TouchableOpacity,
  TextInput,
  ActivityIndicator,
  Alert,
} from 'react-native';
import { useRouter, useLocalSearchParams } from 'expo-router';
import { Ionicons } from '@expo/vector-icons';
import { colors } from '../constants/theme';
import { attendanceApi } from '../services/api/attendanceApi';
import { useLocale } from '../context/LocaleContext';
import {
  formatTime,
  localDateTimeToISO,
  toLocalDateString,
} from '../utils/dateTime';

export default function CorrectionRequestScreen() {
  const router = useRouter();
  const { messages } = useLocale();
  const t = messages.correction;
  const params = useLocalSearchParams<{
    type?: string;
    date?: string;
    attendanceRecordId?: string;
    recordedTimes?: string;
  }>();

  const [requestType, setRequestType] = useState<'corr' | 'late'>(
    params.type === 'late' ? 'late' : 'corr'
  );
  const [recordId, setRecordId] = useState(params.attendanceRecordId || '');
  const [recordedTimesLabel, setRecordedTimesLabel] = useState(
    params.recordedTimes || ''
  );
  const [date, setDate] = useState(params.date || toLocalDateString(new Date()));
  const [checkIn, setCheckIn] = useState('');
  const [checkOut, setCheckOut] = useState('');
  const [reason, setReason] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [sent, setSent] = useState(false);

  // When opened directly without an explicit attendanceRecordId, resolve a real record for the selected date.
  useEffect(() => {
    if (params.attendanceRecordId) return;
    let active = true;
    void (async () => {
      try {
        const res = await attendanceApi.getHistory({
          startDate: date,
          endDate: date,
          pageSize: 1,
        });
        const match = res?.items?.[0];
        if (!active) return;
        if (match) {
          setRecordId(match.id);
          setRecordedTimesLabel(
            `In ${formatTime(match.checkInTime)} · Out ${formatTime(match.checkOutTime)}`
          );
        } else {
          setRecordId('');
          setRecordedTimesLabel('');
        }
      } catch {
        if (!active) return;
        setRecordId('');
      }
    })();
    return () => {
      active = false;
    };
  }, [date, params.attendanceRecordId]);

  const handleSubmit = async () => {
    if (!recordId) {
      Alert.alert(t.noRecordAlertTitle, t.noRecordAlertBody);
      return;
    }
    if (!reason.trim()) {
      Alert.alert(t.requiredFieldTitle, t.requiredReasonBody);
      return;
    }

    const checkInISO = checkIn.trim() ? localDateTimeToISO(date, checkIn) : undefined;
    const checkOutISO = checkOut.trim() ? localDateTimeToISO(date, checkOut) : undefined;
    if (checkIn.trim() && !checkInISO) {
      Alert.alert(t.invalidInTitle, t.invalidTimeBody);
      return;
    }
    if (checkOut.trim() && !checkOutISO) {
      Alert.alert(t.invalidOutTitle, t.invalidTimeBody);
      return;
    }
    if (!checkInISO && !checkOutISO) {
      Alert.alert(t.requestedTimeTitle, t.requestedTimeBody);
      return;
    }

    setSubmitting(true);
    try {
      await attendanceApi.submitCorrection({
        attendanceRecordId: recordId,
        requestedCheckInTime: checkInISO || undefined,
        requestedCheckOutTime: checkOutISO || undefined,
        reason: reason.trim(),
      });

      setSent(true);
    } catch (err: any) {
      Alert.alert(
        t.submissionFailedTitle,
        err.message || t.submissionFailedBody
      );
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
        <Text style={styles.headerTitle}>{t.screenTitle}</Text>
      </View>

      {!sent ? (
        <ScrollView
          contentContainerStyle={styles.scrollContent}
          showsVerticalScrollIndicator={false}
          keyboardShouldPersistTaps="handled"
        >
          {/* Segmented Radio Control */}
          <View style={styles.segmentedContainer}>
            <TouchableOpacity
              style={[
                styles.segmentTab,
                requestType === 'corr' && styles.segmentTabActive,
              ]}
              onPress={() => setRequestType('corr')}
              activeOpacity={0.8}
            >
              <Text
                style={[
                  styles.segmentText,
                  requestType === 'corr' && styles.segmentTextActive,
                ]}
              >
                {t.correctTimes}
              </Text>
            </TouchableOpacity>

            <TouchableOpacity
              style={[
                styles.segmentTab,
                requestType === 'late' && styles.segmentTabActive,
              ]}
              onPress={() => setRequestType('late')}
              activeOpacity={0.8}
            >
              <Text
                style={[
                  styles.segmentText,
                  requestType === 'late' && styles.segmentTextActive,
                ]}
              >
                {t.lateSubmission}
              </Text>
            </TouchableOpacity>
          </View>

          {/* Attendance Date */}
          <View style={styles.fieldGroup}>
            <Text style={styles.fieldLabel}>{t.attendanceDate}</Text>
            <TextInput
              style={styles.input}
              value={date}
              onChangeText={setDate}
              placeholder="YYYY-MM-DD"
              placeholderTextColor={colors.textMuted}
            />
          </View>

          {/* Recorded Info Strip */}
          <View style={styles.recordedStrip}>
            <Text style={styles.recordedLabel}>{t.recordedLabel}</Text>
            <Text style={styles.recordedValue}>
              {recordedTimesLabel || t.noRecordForDate}
            </Text>
          </View>

          {/* Requested Times 2 Columns */}
          <View style={styles.rowInputs}>
            <View style={[styles.fieldGroup, { flex: 1 }]}>
              <Text style={styles.fieldLabel}>{t.requestedCheckIn}</Text>
              <TextInput
                style={styles.input}
                value={checkIn}
                onChangeText={setCheckIn}
                placeholder="HH:MM"
                placeholderTextColor={colors.textMuted}
              />
            </View>

            <View style={[styles.fieldGroup, { flex: 1 }]}>
              <Text style={styles.fieldLabel}>{t.requestedCheckOut}</Text>
              <TextInput
                style={styles.input}
                value={checkOut}
                onChangeText={setCheckOut}
                placeholder="HH:MM"
                placeholderTextColor={colors.textMuted}
              />
            </View>
          </View>

          {/* Reason Field */}
          <View style={styles.fieldGroup}>
            <View style={styles.labelRow}>
              <Text style={styles.fieldLabel}>{t.reason}</Text>
              <Text style={styles.requiredAsterisk}>*</Text>
            </View>
            <TextInput
              style={styles.textArea}
              value={reason}
              onChangeText={setReason}
              placeholder={t.reasonPlaceholder}
              placeholderTextColor={colors.textMuted}
              multiline
              numberOfLines={4}
              textAlignVertical="top"
            />
            <Text style={styles.helperText}>
              {t.helperText}
            </Text>
          </View>

          {/* Submit Button */}
          <TouchableOpacity
            style={[styles.submitButton, submitting && { opacity: 0.8 }]}
            activeOpacity={0.8}
            onPress={handleSubmit}
            disabled={submitting}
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
            {t.sentSubtitle}
          </Text>

          <TouchableOpacity
            style={styles.viewRequestsButton}
            activeOpacity={0.8}
            onPress={() => router.replace('/my-requests')}
          >
            <Text style={styles.viewRequestsButtonText}>{t.viewMyRequests}</Text>
          </TouchableOpacity>

          <TouchableOpacity
            style={styles.backToAttendanceLink}
            activeOpacity={0.7}
            onPress={() => router.replace('/(tabs)/attendance')}
          >
            <Text style={styles.backToAttendanceText}>{t.backToAttendance}</Text>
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
  segmentedContainer: {
    flexDirection: 'row',
    backgroundColor: '#E4E9F3',
    borderRadius: 14,
    padding: 4,
    gap: 4,
  },
  segmentTab: {
    flex: 1,
    minHeight: 44,
    borderRadius: 10,
    alignItems: 'center',
    justifyContent: 'center',
  },
  segmentTabActive: {
    backgroundColor: '#ffffff',
    shadowColor: colors.primary,
    shadowOpacity: 0.15,
    shadowRadius: 3,
    shadowOffset: { width: 0, height: 1 },
    elevation: 2,
  },
  segmentText: {
    fontSize: 13,
    fontWeight: '600',
    color: colors.textSecondary,
  },
  segmentTextActive: {
    color: colors.primary,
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
  recordedStrip: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    paddingVertical: 12,
    paddingHorizontal: 14,
    borderRadius: 14,
    backgroundColor: '#ffffff',
  },
  recordedLabel: {
    fontSize: 13,
    color: colors.textSecondary,
  },
  recordedValue: {
    fontSize: 13,
    fontWeight: '600',
    color: colors.textPrimary,
  },
  rowInputs: {
    flexDirection: 'row',
    gap: 10,
  },
  textArea: {
    minHeight: 96,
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
  helperText: {
    fontSize: 12,
    color: colors.textSecondary,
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
  backToAttendanceLink: {
    minHeight: 44,
    alignItems: 'center',
    justifyContent: 'center',
  },
  backToAttendanceText: {
    fontSize: 14,
    fontWeight: '500',
    color: colors.primary,
  },
});
