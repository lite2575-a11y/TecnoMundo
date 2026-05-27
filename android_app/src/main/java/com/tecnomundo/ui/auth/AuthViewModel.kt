package com.tecnomundo.ui.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnomundo.data.repository.AuthRepository
import com.tecnomundo.data.repository.UserProfile
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class AuthViewModel(private val authRepository: AuthRepository) : ViewModel() {

    private val _uiState = MutableStateFlow<AuthState>(AuthState.Idle)
    val uiState: StateFlow<AuthState> = _uiState.asStateFlow()

    fun login(username: String, password: String) {
        if (username.isBlank() || password.isBlank()) {
            _uiState.value = AuthState.Error("Ingrese usuario y contraseña")
            return
        }

        _uiState.value = AuthState.Loading
        viewModelScope.launch {
            val result = authRepository.login(username, password)
            result.onSuccess {
                checkCurrentSession()
            }.onFailure { error ->
                _uiState.value = AuthState.Error(error.message ?: "Error de conexión")
            }
        }
    }

    fun register(username: String, password: String) {
        if (username.isBlank() || password.isBlank()) {
            _uiState.value = AuthState.Error("Ingrese usuario y contraseña")
            return
        }

        _uiState.value = AuthState.Loading
        viewModelScope.launch {
            val result = authRepository.register(username, password)
            result.onSuccess { message ->
                login(username, password)
            }.onFailure { error ->
                _uiState.value = AuthState.Error(error.message ?: "Error en el registro")
            }
        }
    }

    fun checkCurrentSession() {
        val user = authRepository.getCurrentUser()
        if (user != null) {
            _uiState.value = AuthState.Success(user)
        } else {
            _uiState.value = AuthState.Idle
        }
    }

    fun logout() {
        viewModelScope.launch {
            authRepository.logout()
            _uiState.value = AuthState.Idle
        }
    }

    fun isLoggedIn(): Boolean = authRepository.isLoggedIn()

    fun resetState() {
        _uiState.value = AuthState.Idle
    }
}