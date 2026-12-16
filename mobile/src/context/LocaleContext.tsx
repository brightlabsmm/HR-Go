import React, { createContext, useCallback, useContext, useEffect, useState } from 'react';
import AsyncStorage from '@react-native-async-storage/async-storage';

export type MobileLocale = 'en' | 'my';

const STORAGE_KEY = 'hrgo_mobile_locale';

const MESSAGES = {
  en: {
    tabs: {
      home: 'Home',
      calendar: 'Calendar',
      attendance: 'Attendance',
      profile: 'Profile',
    },
    home: {
      greeting: 'Mingalaba,',
      quickActions: 'Quick actions',
      overtime: 'Overtime',
      attendance: 'Attendance',
      leave: 'Leave',
      requests: 'Requests',
      reports: 'Reports',
      exit: 'Exit',
      thisWeek: 'This week',
      viewCalendar: 'View calendar',
      checkInLabel: 'Check in',
      checkOutLabel: 'Check out',
      workedLabel: 'Worked',
    },
    profile: {
      assignedShift: 'Assigned shift',
      personalInfo: 'Personal information',
      phone: 'Phone',
      dateOfJoining: 'Date of joining',
      dateOfBirth: 'Date of birth',
      genderMarital: 'Gender · Marital status',
      emergencyContact: 'Emergency contact',
      positionHistory: 'Position history',
      noPositionChanges: 'No position changes recorded.',
      myReports: 'My reports',
      exitResignation: 'Exit & resignation',
      language: 'Language',
      changePassword: 'Change password',
      offlineSync: 'This device & offline sync',
      signOut: 'Sign out',
      signOutConfirm: 'Are you sure you want to sign out?',
      cancel: 'Cancel',
    },
    reports: {
      title: 'My Reports',
      subtitle: 'Personal attendance, overtime, and leave summary',
      yearLabel: 'Year',
      attendanceHeading: 'Attendance summary',
      totalDays: 'Total records',
      presentDays: 'Present',
      lateDays: 'Late',
      absentDays: 'Absent',
      workedHours: 'Worked hours',
      lateMinutes: 'Late minutes',
      overtimeHeading: 'Overtime summary',
      otRequests: 'Total requests',
      otApproved: 'Approved',
      otMinutes: 'Approved overtime',
      leaveHeading: 'Leave balances',
      noLeaveBalances: 'No leave balance records found for this year.',
      allocated: 'Allocated',
      used: 'Used',
      pending: 'Pending',
      remaining: 'Remaining',
      loadError: 'Unable to load summary report.',
    },
    exit: {
      title: 'Exit & Resignation',
      subtitle: 'Submit resignation requests and track your exit status',
      formHeading: 'Submit resignation request',
      effectiveDate: 'Last working / effective date (YYYY-MM-DD)',
      reason: 'Reason',
      reasonPlaceholder: 'Explain your resignation reason...',
      submit: 'Submit Resignation',
      submitting: 'Submitting...',
      confirmTitle: 'Submit Resignation?',
      confirmBody: 'Your HR team will review this resignation request.',
      cancel: 'Cancel',
      confirm: 'Confirm',
      successTitle: 'Resignation Submitted',
      successBody: 'Your resignation request has been recorded for HR review.',
      invalidDate: 'Please enter a valid effective date (YYYY-MM-DD).',
      missingReason: 'Please provide a reason for your resignation.',
      historyHeading: 'Exit records',
      emptyHistory: 'No exit or resignation records found.',
      effective: 'Effective',
      recorded: 'Recorded',
      loadError: 'Unable to load exit records.',
    },
  },
  my: {
    tabs: {
      home: 'ပင်မ',
      calendar: 'ပြက္ခဒိန်',
      attendance: 'ရုံးတက်ချိန်',
      profile: 'Profile',
    },
    home: {
      greeting: 'မင်္ဂလာပါ၊',
      quickActions: 'အမြန်လုပ်ဆောင်ချက်များ',
      overtime: 'အချိန်ပို',
      attendance: 'ရုံးတက်ချိန်',
      leave: 'ခွင့်',
      requests: 'တောင်းဆိုချက်',
      reports: 'အစီရင်ခံစာ',
      exit: 'အလုပ်ထွက်ရန်',
      thisWeek: 'ယခုအပတ်',
      viewCalendar: 'ပြက္ခဒိန်ကြည့်ရန်',
      checkInLabel: 'ရုံးဝင်ချိန်',
      checkOutLabel: 'ရုံးဆင်းချိန်',
      workedLabel: 'အလုပ်ချိန်',
    },
    profile: {
      assignedShift: 'သတ်မှတ်ထားသော အဆိုင်း',
      personalInfo: 'ကိုယ်ရေးအချက်အလက်',
      phone: 'ဖုန်းနံပါတ်',
      dateOfJoining: 'အလုပ်စဝင်သည့်ရက်',
      dateOfBirth: 'မွေးနေ့',
      genderMarital: 'ကျား/မ · အိမ်ထောင်ရေး',
      emergencyContact: 'အရေးပေါ် ဆက်သွယ်ရန်',
      positionHistory: 'ရာထူးမှတ်တမ်း',
      noPositionChanges: 'ရာထူးပြောင်းလဲမှု မှတ်တမ်းမရှိသေးပါ။',
      myReports: 'ကျွန်ုပ်၏ အစီရင်ခံစာ',
      exitResignation: 'အလုပ်ထွက်ခြင်း / နှုတ်ထွက်လွှာ',
      language: 'ဘာသာစကား',
      changePassword: 'Password ပြောင်းရန်',
      offlineSync: 'စက်နှင့် Offline Sync',
      signOut: 'ထွက်ရန်',
      signOutConfirm: 'Account မှ ထွက်လိုသည်မှာ သေချာပါသလား။',
      cancel: 'ပယ်ဖျက်ရန်',
    },
    reports: {
      title: 'ကျွန်ုပ်၏ အစီရင်ခံစာ',
      subtitle: 'ရုံးတက်ချိန်၊ အချိန်ပိုနှင့် ခွင့်လက်ကျန် အနှစ်ချုပ်',
      yearLabel: 'နှစ်',
      attendanceHeading: 'ရုံးတက်ချိန် အနှစ်ချုပ်',
      totalDays: 'စုစုပေါင်းရက်',
      presentDays: 'တက်ရောက်ရက်',
      lateDays: 'နောက်ကျရက်',
      absentDays: 'ပျက်ကွက်ရက်',
      workedHours: 'စုစုပေါင်း နာရီ',
      lateMinutes: 'နောက်ကျမိနစ်',
      overtimeHeading: 'အချိန်ပို အနှစ်ချုပ်',
      otRequests: 'တောင်းဆိုမှု စုစုပေါင်း',
      otApproved: 'အတည်ပြုပြီး',
      otMinutes: 'အတည်ပြု အချိန်ပို',
      leaveHeading: 'ခွင့်လက်ကျန်များ',
      noLeaveBalances: 'ယခုနှစ်အတွက် ခွင့်လက်ကျန် မှတ်တမ်းမရှိပါ။',
      allocated: 'ခွင့်ပြုရက်',
      used: 'သုံးပြီး',
      pending: 'စောင့်ဆိုင်းဆဲ',
      remaining: 'လက်ကျန်',
      loadError: 'အစီရင်ခံစာ ဖတ်ယူ၍မရပါ။',
    },
    exit: {
      title: 'အလုပ်ထွက်ခြင်းနှင့် နှုတ်ထွက်လွှာ',
      subtitle: 'နှုတ်ထွက်လွှာ တင်ရန်နှင့် အခြေအနေ ကြည့်ရှုရန်',
      formHeading: 'နှုတ်ထွက်လွှာ တင်ရန်',
      effectiveDate: 'အကျုံးဝင်မည့် နောက်ဆုံးရက် (YYYY-MM-DD)',
      reason: 'အကြောင်းရင်း',
      reasonPlaceholder: 'နှုတ်ထွက်ရသည့် အကြောင်းရင်း ရေးပါ...',
      submit: 'နှုတ်ထွက်လွှာ တင်ရန်',
      submitting: 'တင်သွင်းနေသည်...',
      confirmTitle: 'နှုတ်ထွက်လွှာ တင်မည်လား။',
      confirmBody: 'သင့်နှုတ်ထွက်လွှာကို HR မှ စစ်ဆေးပါမည်။',
      cancel: 'ပယ်ဖျက်ရန်',
      confirm: 'အတည်ပြုရန်',
      successTitle: 'တင်သွင်းပြီးပါပြီ',
      successBody: 'သင့်နှုတ်ထွက်လွှာကို HR စစ်ဆေးရန် မှတ်တမ်းတင်ပြီးပါပြီ။',
      invalidDate: 'ရက်စွဲပုံစံ မှန်ကန်စွာ ထည့်ပါ (YYYY-MM-DD)။',
      missingReason: 'နှုတ်ထွက်ရသည့် အကြောင်းရင်း ထည့်ပါ။',
      historyHeading: 'အလုပ်ထွက် မှတ်တမ်းများ',
      emptyHistory: 'အလုပ်ထွက် မှတ်တမ်း မရှိသေးပါ။',
      effective: 'အကျုံးဝင်ရက်',
      recorded: 'မှတ်တမ်းတင်ရက်',
      loadError: 'အချက်အလက် ဖတ်ယူ၍မရပါ။',
    },
  },
} as const;

type Dictionary = typeof MESSAGES.en;

interface LocaleContextValue {
  locale: MobileLocale;
  setLocale: (next: MobileLocale) => Promise<void>;
  messages: Dictionary;
}

const LocaleContext = createContext<LocaleContextValue | undefined>(undefined);

export function LocaleProvider({ children }: { children: React.ReactNode }) {
  const [locale, setLocaleState] = useState<MobileLocale>('en');

  useEffect(() => {
    void (async () => {
      try {
        const stored = await AsyncStorage.getItem(STORAGE_KEY);
        if (stored === 'my' || stored === 'en') {
          setLocaleState(stored);
        }
      } catch {
        // Ignore storage errors and keep default English
      }
    })();
  }, []);

  const setLocale = useCallback(async (next: MobileLocale) => {
    setLocaleState(next);
    try {
      await AsyncStorage.setItem(STORAGE_KEY, next);
    } catch {
      // Ignore storage persistence failure
    }
  }, []);

  const messages = MESSAGES[locale] as Dictionary;

  return (
    <LocaleContext.Provider value={{ locale, setLocale, messages }}>
      {children}
    </LocaleContext.Provider>
  );
}

export function useLocale() {
  const ctx = useContext(LocaleContext);
  if (!ctx) {
    throw new Error('useLocale must be used inside LocaleProvider');
  }
  return ctx;
}
