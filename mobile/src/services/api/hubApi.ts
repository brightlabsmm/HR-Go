import { apiClient } from './client';

export interface MobileDashboardResponse {
  profile?: {
    employeeId: string;
    employeeCode: string;
    employeeName: string;
    branchName?: string;
    departmentName?: string;
    positionName?: string;
    employmentStatus: string;
  };
  todayAttendance: {
    attendanceDate: string;
    status: string;
    checkIn?: string;
    checkOut?: string;
    workedMinutes: number;
    lateMinutes: number;
  };
  assignedShift?: {
    shiftId: string;
    shiftName: string;
    startTime: string;
    endTime: string;
    breakMinutes: number;
  };
  pendingRequests: {
    leave: number;
    overtime: number;
    corrections: number;
    total: number;
  };
  generatedAt: string;
}

export interface MobileExitRecord {
  id: string;
  organizationId: string;
  employeeId: string;
  exitType: string;
  effectiveDate: string;
  reason?: string;
  decisionStatus: string;
  recordedAt: string;
  createdAt: string;
}

export interface MobileExitListResponse {
  items: MobileExitRecord[];
  totalItems: number;
  page: number;
  pageSize: number;
  totalPages: number;
}

export interface SubmitResignationInput {
  effectiveDate: string;
  reason: string;
}

export interface MobileReportSummaryResponse {
  employeeId: string;
  period: {
    from?: string;
    to?: string;
  };
  year: number;
  generatedAt: string;
  attendance: {
    totalDays?: number;
    presentDays?: number;
    lateDays?: number;
    absentDays?: number;
    workedMinutes?: number;
    lateMinutes?: number;
    earlyLeaveMinutes?: number;
  };
  overtime: {
    totalRequests?: number;
    approvedCount?: number;
    pendingCount?: number;
    rejectedCount?: number;
    approvedMinutes?: number;
  };
  leaveBalances: {
    leaveTypeId?: string;
    leaveTypeCode?: string;
    leaveTypeName?: string;
    allocatedDays?: number;
    usedDays?: number;
    pendingDays?: number;
    remainingDays?: number;
  }[];
}

export const hubApi = {
  getDashboard: (): Promise<MobileDashboardResponse> =>
    apiClient.get<MobileDashboardResponse>('/workspace/mobile/dashboard'),

  listOwnExits: (params?: { page?: number; pageSize?: number }): Promise<MobileExitListResponse> => {
    const qs = new URLSearchParams();
    if (params?.page) qs.append('page', String(params.page));
    if (params?.pageSize) qs.append('pageSize', String(params.pageSize));
    const q = qs.toString();
    return apiClient.get<MobileExitListResponse>(
      `/workspace/mobile/exits${q ? `?${q}` : ''}`
    );
  },

  submitResignation: (input: SubmitResignationInput): Promise<MobileExitRecord> =>
    apiClient.post<MobileExitRecord>('/workspace/mobile/exits/resignation', input),

  getReportSummary: (params?: {
    from?: string;
    to?: string;
    year?: number;
  }): Promise<MobileReportSummaryResponse> => {
    const qs = new URLSearchParams();
    if (params?.from) qs.append('from', params.from);
    if (params?.to) qs.append('to', params.to);
    if (params?.year) qs.append('year', String(params.year));
    const q = qs.toString();
    return apiClient.get<MobileReportSummaryResponse>(
      `/workspace/mobile/reports/summary${q ? `?${q}` : ''}`
    );
  },
};
