import React, { useState, useEffect, useCallback } from 'react';
import {
  View,
  Text,
  TouchableOpacity,
  StyleSheet,
  ScrollView,
  RefreshControl,
  ActivityIndicator,
} from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Feather } from '@expo/vector-icons';
import { Colors } from '../../constants/theme';
import { Badge } from '../../components/Badge';
import { attendanceApi } from '../../services/api/attendanceApi';
import { profileApi } from '../../services/api/profileApi';
import { useAuth } from '../../context/AuthContext';
import { useLocale } from '../../context/LocaleContext';
import { MobileShiftResponse } from '../../services/api/types';
import { formatTime, toLocalDateString } from '../../utils/dateTime';

interface CalendarDayView {
  day: number;
  dow: number;
  rawDate: string;
  status: string;
  inTime: string;
  outTime: string;
  note: string;
  title: string;
  badgeBg: string;
  badgeFg: string;
  dot: string;
}

export default function CalendarScreen() {
  const router = useRouter();
  const { user } = useAuth();
  const { messages } = useLocale();
  const t = messages.calendar;
  const now = new Date();

  const [currentYear, setCurrentYear] = useState<number>(now.getFullYear());
  const [currentMonth, setCurrentMonth] = useState<number>(now.getMonth() + 1);
  const [selectedDayNum, setSelectedDayNum] = useState<number>(now.getDate());
  const [monthDays, setMonthDays] = useState<CalendarDayView[]>([]);
  const [shiftData, setShiftData] = useState<MobileShiftResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [refreshing, setRefreshing] = useState<boolean>(false);

  const fetchCalendar = useCallback(async (year: number, month: number) => {
    setLoading(true);
    try {
      const [res, shiftRes] = await Promise.all([
        attendanceApi.getCalendar(year, month),
        profileApi.getShift().catch(() => null),
      ]);
      if (shiftRes) setShiftData(shiftRes);

      const mapped: CalendarDayView[] = (res?.days ?? []).map((d, index) => {
        const dateObj = new Date(`${d.date.slice(0, 10)}T00:00:00`);
        const dayNum = dateObj.getDate() || index + 1;
        const dow = dateObj.getDay() || 0;

        let badgeBg: string = Colors.status.off.bg;
        let badgeFg: string = Colors.status.off.text;
        let dot: string = 'transparent';
        let title: string = t.workDay;

        const normalizedStatus = (d.status || 'DAY OFF').toUpperCase();
        if (normalizedStatus === 'PRESENT') {
          dot = Colors.status.present.dot;
          badgeBg = Colors.status.present.bg;
          badgeFg = Colors.status.present.text;
          title = t.workedFullShift;
        } else if (normalizedStatus === 'LATE') {
          dot = Colors.status.late.dot;
          badgeBg = Colors.status.late.bg;
          badgeFg = Colors.status.late.text;
          title = t.lateArrival;
        } else if (normalizedStatus === 'ABSENT') {
          dot = Colors.status.absent.dot;
          badgeBg = Colors.status.absent.bg;
          badgeFg = Colors.status.absent.text;
          title = t.noAttendanceRecorded;
        } else if (d.isHoliday || normalizedStatus === 'HOLIDAY') {
          dot = Colors.status.holiday.dot;
          badgeBg = Colors.status.holiday.bg;
          badgeFg = Colors.status.holiday.text;
          title = d.holidayName || t.holiday;
        } else if (normalizedStatus === 'WORKING' || normalizedStatus === 'TODAY') {
          dot = Colors.status.today.dot;
          badgeBg = Colors.status.today.bg;
          badgeFg = Colors.status.today.text;
          title = t.workingToday;
        }

        return {
          day: dayNum,
          dow,
          rawDate: d.date.slice(0, 10),
          status: normalizedStatus,
          inTime: formatTime(d.checkInTime),
          outTime: formatTime(d.checkOutTime),
          note: d.isHoliday ? t.paidHoliday : d.checkInTime ? t.recorded : t.noPunches,
          title,
          badgeBg,
          badgeFg,
          dot,
        };
      });

      setMonthDays(mapped);
    } catch {
      setMonthDays([]);
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, []);

  useEffect(() => {
    void fetchCalendar(currentYear, currentMonth);
  }, [fetchCalendar, currentYear, currentMonth]);

  const onRefresh = () => {
    setRefreshing(true);
    void fetchCalendar(currentYear, currentMonth);
  };

  const handlePrevMonth = () => {
    if (currentMonth === 1) {
      setCurrentMonth(12);
      setCurrentYear((y) => y - 1);
    } else {
      setCurrentMonth((m) => m - 1);
    }
  };

  const handleNextMonth = () => {
    if (currentMonth === 12) {
      setCurrentMonth(1);
      setCurrentYear((y) => y + 1);
    } else {
      setCurrentMonth((m) => m + 1);
    }
  };

  const monthNames = [
    'January', 'February', 'March', 'April', 'May', 'June',
    'July', 'August', 'September', 'October', 'November', 'December',
  ];
  const monthTitle = `${monthNames[currentMonth - 1]} ${currentYear}`;
  const selectedDateObj = new Date(currentYear, currentMonth - 1, selectedDayNum);

  const selectedDay: CalendarDayView = monthDays.find((d) => d.day === selectedDayNum) || {
    day: selectedDayNum,
    dow: selectedDateObj.getDay(),
    rawDate: toLocalDateString(selectedDateObj),
    status: t.dayOff,
    inTime: '--:--',
    outTime: '--:--',
    note: t.noAttendanceRecord,
    title: t.noPunchesRecorded,
    badgeBg: Colors.status.off.bg,
    badgeFg: Colors.status.off.text,
    dot: 'transparent',
  };

  const dowNames = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
  const fullDateLabel = `${dowNames[selectedDay.dow]}, ${selectedDay.day} ${monthNames[currentMonth - 1]} ${currentYear}`;
  const shiftSummary = shiftData
    ? `${shiftData.shiftName} · ${shiftData.startTime}–${shiftData.endTime}`
    : t.defaultShift;

  return (
    <SafeAreaView style={styles.container} edges={['top']}>
      <ScrollView
        contentContainerStyle={styles.scrollContent}
        showsVerticalScrollIndicator={false}
        refreshControl={
          <RefreshControl refreshing={refreshing} onRefresh={onRefresh} tintColor={Colors.primary} />
        }
      >
        {/* Header */}
        <View style={styles.header}>
          <Text style={styles.screenTitle}>{t.title}</Text>
          <View style={styles.headerShiftBadge}>
            <Feather name="clock" size={13} color={Colors.accentDark} />
            <Text style={styles.headerShiftText}>{shiftSummary}</Text>
          </View>
        </View>

        {/* Month Selector Bar */}
        <View style={styles.monthCard}>
          <View style={styles.monthHeaderRow}>
            <TouchableOpacity
              style={styles.monthNavBtn}
              onPress={handlePrevMonth}
              activeOpacity={0.7}
            >
              <Feather name="chevron-left" size={18} color={Colors.textSubtle} />
            </TouchableOpacity>

            <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
              <Text style={styles.monthTitle}>{monthTitle}</Text>
              {loading && <ActivityIndicator size="small" color={Colors.accent} />}
            </View>

            <TouchableOpacity
              style={styles.monthNavBtn}
              onPress={handleNextMonth}
              activeOpacity={0.7}
            >
              <Feather name="chevron-right" size={18} color={Colors.textSubtle} />
            </TouchableOpacity>
          </View>

          {/* DOW Header */}
          <View style={styles.dowHeaderRow}>
            {['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'].map((d, i) => (
              <Text key={i} style={styles.dowLabel}>
                {d}
              </Text>
            ))}
          </View>

          {/* Days Grid */}
          <View style={styles.daysGrid}>
            {monthDays.map((d) => {
              const isSelected = d.day === selectedDayNum;
              const isToday = d.status === 'TODAY' || (d.status as string) === 'WORKING';

              return (
                <TouchableOpacity
                  key={d.day}
                  style={[
                    styles.dayCell,
                    isSelected && styles.dayCellSelected,
                    isToday && !isSelected && styles.dayCellToday,
                  ]}
                  onPress={() => setSelectedDayNum(d.day)}
                  activeOpacity={0.7}
                >
                  <Text
                    style={[
                      styles.dayNumText,
                      isSelected && styles.dayNumTextSelected,
                      d.status === 'DAY OFF' && !isSelected && styles.dayNumTextOff,
                    ]}
                  >
                    {d.day}
                  </Text>
                  {d.dot !== 'transparent' && (
                    <View
                      style={[
                        styles.dayDot,
                        { backgroundColor: isSelected ? Colors.white : d.dot },
                      ]}
                    />
                  )}
                </TouchableOpacity>
              );
            })}
          </View>
        </View>

        {/* Selected Day Detail Card */}
        <View style={styles.detailCard}>
          <View style={styles.detailHeaderRow}>
            <View>
              <Text style={styles.detailDate}>{fullDateLabel}</Text>
              <Text style={styles.detailTitle}>{selectedDay.title}</Text>
            </View>
            <Badge label={selectedDay.status} bg={selectedDay.badgeBg} fg={selectedDay.badgeFg} />
          </View>

          {/* Punches & Duration Grid */}
          <View style={styles.punchesGrid}>
            <View style={styles.punchBox}>
              <Text style={styles.punchBoxLabel}>{t.checkIn}</Text>
              <Text style={styles.punchBoxValue}>{selectedDay.inTime}</Text>
              <Text style={styles.punchBoxSub}>
                {selectedDay.status === 'LATE' ? t.lateArrival : t.shiftStart}
              </Text>
            </View>

            <View style={styles.punchBox}>
              <Text style={styles.punchBoxLabel}>{t.checkOut}</Text>
              <Text style={styles.punchBoxValue}>{selectedDay.outTime}</Text>
              <Text style={styles.punchBoxSub}>
                {selectedDay.outTime !== '--:--' ? t.shiftEnd : t.notRecorded}
              </Text>
            </View>

            <View style={styles.punchBox}>
              <Text style={styles.punchBoxLabel}>{t.statusNote}</Text>
              <Text style={styles.punchBoxValue}>{selectedDay.note}</Text>
              <Text style={styles.punchBoxSub}>{t.validated}</Text>
            </View>
          </View>

          {/* Shift Details Box */}
          <View style={styles.shiftDetailsBox}>
            <View style={styles.shiftDetailsRow}>
              <Feather name="clock" size={15} color={Colors.textMuted} />
              <Text style={styles.shiftDetailsLabel}>{t.assignedShift}</Text>
              <Text style={styles.shiftDetailsValue}>
                {shiftData
                  ? `${shiftData.shiftName} (${shiftData.startTime} – ${shiftData.endTime})`
                  : t.defaultShift}
              </Text>
            </View>
            <View style={styles.shiftDetailsRow}>
              <Feather name="coffee" size={15} color={Colors.textMuted} />
              <Text style={styles.shiftDetailsLabel}>{t.breakAllowance}</Text>
              <Text style={styles.shiftDetailsValue}>
                {shiftData ? `${shiftData.breakMinutes ?? 0} ${t.minutesUnit}` : '—'}
              </Text>
            </View>
          </View>

          {/* Actions Button */}
          <View style={styles.actionButtonsRow}>
            <TouchableOpacity
              style={styles.detailActionBtn}
              onPress={() =>
                router.push({
                  pathname: '/attendance-detail',
                  params: {
                    rawDate: selectedDay.rawDate,
                    date: fullDateLabel,
                    status: selectedDay.status,
                    day: String(selectedDay.day),
                    shiftLabel: shiftSummary,
                    checkInTime: selectedDay.inTime,
                    checkOutTime: selectedDay.outTime,
                    branchName: user?.branchName || '',
                    notes: selectedDay.note,
                  },
                })
              }
              activeOpacity={0.8}
            >
              <Text style={styles.detailActionText}>{t.viewFullDayDetails}</Text>
              <Feather name="arrow-right" size={15} color={Colors.accentDark} />
            </TouchableOpacity>
          </View>
        </View>

        {/* Legend */}
        <View style={styles.legendCard}>
          <Text style={styles.legendTitle}>{t.legend}</Text>
          <View style={styles.legendGrid}>
            <View style={styles.legendItem}>
              <View style={[styles.legendDot, { backgroundColor: Colors.status.present.dot }]} />
              <Text style={styles.legendLabel}>{t.present}</Text>
            </View>
            <View style={styles.legendItem}>
              <View style={[styles.legendDot, { backgroundColor: Colors.status.late.dot }]} />
              <Text style={styles.legendLabel}>{t.late}</Text>
            </View>
            <View style={styles.legendItem}>
              <View style={[styles.legendDot, { backgroundColor: Colors.status.absent.dot }]} />
              <Text style={styles.legendLabel}>{t.absent}</Text>
            </View>
            <View style={styles.legendItem}>
              <View style={[styles.legendDot, { backgroundColor: Colors.status.holiday.dot }]} />
              <Text style={styles.legendLabel}>{t.holidayLabel}</Text>
            </View>
          </View>
        </View>
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: Colors.background,
  },
  scrollContent: {
    paddingHorizontal: 20,
    paddingTop: 12,
    paddingBottom: 28,
    gap: 16,
  },
  header: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
  },
  screenTitle: {
    fontSize: 22,
    fontWeight: '700',
    color: Colors.textNavy,
  },
  headerShiftBadge: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
    paddingVertical: 5,
    paddingHorizontal: 10,
    borderRadius: 999,
    backgroundColor: Colors.accentLight,
  },
  headerShiftText: {
    fontSize: 11,
    fontWeight: '600',
    color: Colors.accentDark,
  },
  monthCard: {
    backgroundColor: Colors.white,
    borderRadius: 20,
    padding: 16,
    gap: 12,
    shadowColor: '#000',
    shadowOpacity: 0.03,
    shadowRadius: 5,
    shadowOffset: { width: 0, height: 2 },
    elevation: 2,
  },
  monthHeaderRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
  },
  monthNavBtn: {
    width: 36,
    height: 36,
    borderRadius: 18,
    backgroundColor: Colors.inputBg,
    alignItems: 'center',
    justifyContent: 'center',
  },
  monthTitle: {
    fontSize: 16,
    fontWeight: '700',
    color: Colors.textNavy,
  },
  dowHeaderRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    paddingVertical: 4,
    borderBottomWidth: 1,
    borderBottomColor: Colors.borderLight,
  },
  dowLabel: {
    flex: 1,
    textAlign: 'center',
    fontSize: 11,
    fontWeight: '600',
    color: Colors.textMuted,
  },
  daysGrid: {
    flexDirection: 'row',
    flexWrap: 'wrap',
  },
  dayCell: {
    width: `${100 / 7}%`,
    height: 44,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: 12,
  },
  dayCellSelected: {
    backgroundColor: Colors.primary,
  },
  dayCellToday: {
    backgroundColor: Colors.accentLight,
  },
  dayNumText: {
    fontSize: 14,
    fontWeight: '600',
    color: Colors.text,
  },
  dayNumTextSelected: {
    color: Colors.white,
  },
  dayNumTextOff: {
    color: Colors.textDisabled,
    fontWeight: '400',
  },
  dayDot: {
    width: 4,
    height: 4,
    borderRadius: 2,
    marginTop: 2,
  },
  detailCard: {
    backgroundColor: Colors.white,
    borderRadius: 20,
    padding: 18,
    gap: 14,
    shadowColor: '#000',
    shadowOpacity: 0.03,
    shadowRadius: 5,
    shadowOffset: { width: 0, height: 2 },
    elevation: 2,
  },
  detailHeaderRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'flex-start',
  },
  detailDate: {
    fontSize: 12,
    color: Colors.textMuted,
    fontWeight: '500',
  },
  detailTitle: {
    fontSize: 17,
    fontWeight: '700',
    color: Colors.textNavy,
    marginTop: 2,
  },
  punchesGrid: {
    flexDirection: 'row',
    gap: 8,
  },
  punchBox: {
    flex: 1,
    backgroundColor: Colors.inputBg,
    borderRadius: 12,
    paddingVertical: 10,
    paddingHorizontal: 8,
    alignItems: 'center',
    gap: 2,
  },
  punchBoxLabel: {
    fontSize: 10,
    color: Colors.textMuted,
    fontWeight: '500',
  },
  punchBoxValue: {
    fontSize: 14,
    fontWeight: '700',
    color: Colors.textNavy,
  },
  punchBoxSub: {
    fontSize: 10,
    color: Colors.textDisabled,
  },
  shiftDetailsBox: {
    backgroundColor: Colors.inputBg,
    borderRadius: 12,
    padding: 12,
    gap: 8,
  },
  shiftDetailsRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
  },
  shiftDetailsLabel: {
    fontSize: 12,
    color: Colors.textMuted,
  },
  shiftDetailsValue: {
    fontSize: 12,
    fontWeight: '600',
    color: Colors.text,
  },
  actionButtonsRow: {
    marginTop: 2,
  },
  detailActionBtn: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: 6,
    height: 44,
    borderRadius: 12,
    backgroundColor: Colors.accentLight,
  },
  detailActionText: {
    fontSize: 13,
    fontWeight: '600',
    color: Colors.accentDark,
  },
  legendCard: {
    backgroundColor: Colors.white,
    borderRadius: 16,
    padding: 14,
    gap: 10,
  },
  legendTitle: {
    fontSize: 12,
    fontWeight: '600',
    color: Colors.textMuted,
    textTransform: 'uppercase',
    letterSpacing: 0.5,
  },
  legendGrid: {
    flexDirection: 'row',
    justifyContent: 'space-around',
  },
  legendItem: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
  },
  legendDot: {
    width: 8,
    height: 8,
    borderRadius: 4,
  },
  legendLabel: {
    fontSize: 12,
    color: Colors.textSubtle,
    fontWeight: '500',
  },
});
