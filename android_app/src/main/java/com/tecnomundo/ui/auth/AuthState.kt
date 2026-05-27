package com.tecnomundo.ui.auth

import com.tecnomundo.data.repository.UserProfile

sealed interface AuthState {
    object Idle : AuthState
    object Loading : AuthState
    data class Success(val profile: UserProfile) : AuthState
    data class Error(val message: String) : AuthState
}