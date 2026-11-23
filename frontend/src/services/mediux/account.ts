import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import type { APIResponse } from "@/types/api/api-response";

// The code to approve aura with on MediUX
export interface MediuxPendingSignIn {
  user_code: string;
  verification_uri: string;
  verification_uri_complete: string;
  expires_at: string;
}

// The MediUX account aura is signed in to
export interface MediuxAccountStatus {
  connected: boolean;
  username?: string;
  avatar_id?: string;
  connected_at?: string;
  needs_reconnect: boolean; // MediUX stopped taking aura's sign in
  pending?: MediuxPendingSignIn;
  error?: string; // Why the last sign in failed
}

export const GetMediuxAccount = async (): Promise<APIResponse<MediuxAccountStatus>> => {
  try {
    const response = await apiClient.get<APIResponse<MediuxAccountStatus>>(`/mediux/account`);
    return response.data;
  } catch (error) {
    return ReturnErrorMessage<MediuxAccountStatus>(error);
  }
};

export const StartMediuxSignIn = async (): Promise<APIResponse<MediuxAccountStatus>> => {
  try {
    const response = await apiClient.post<APIResponse<MediuxAccountStatus>>(`/mediux/account/sign-in`);
    return response.data;
  } catch (error) {
    return ReturnErrorMessage<MediuxAccountStatus>(error);
  }
};

export const SignOutOfMediux = async (): Promise<APIResponse<MediuxAccountStatus>> => {
  try {
    const response = await apiClient.delete<APIResponse<MediuxAccountStatus>>(`/mediux/account`);
    return response.data;
  } catch (error) {
    return ReturnErrorMessage<MediuxAccountStatus>(error);
  }
};
