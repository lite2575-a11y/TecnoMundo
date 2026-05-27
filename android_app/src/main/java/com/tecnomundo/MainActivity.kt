package com.tecnomundo

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.Surface
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.tecnomundo.di.AppContainer
import com.tecnomundo.ui.auth.*
import com.tecnomundo.ui.dashboard.DashboardScreen
import com.tecnomundo.ui.dashboard.DashboardViewModel
import com.tecnomundo.ui.theme.BackgroundLight

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val appContainer = (application as TecnoApplication).container

        val authViewModelFactory = viewModelFactory {
            initializer { AuthViewModel(appContainer.authRepository) }
        }
        val dashboardViewModelFactory = viewModelFactory {
            initializer { DashboardViewModel(appContainer.productRepository) }
        }

        setContent {
            Surface(
                modifier = Modifier.fillMaxSize(),
                color = BackgroundLight
            ) {
                val authViewModel: AuthViewModel = viewModel(factory = authViewModelFactory)
                val dashboardViewModel: DashboardViewModel = viewModel(factory = dashboardViewModelFactory)

                var currentScreen by remember { mutableStateOf("welcome") }
                val authState by authViewModel.uiState.collectAsState()

                LaunchedEffect(Unit) {
                    authViewModel.checkCurrentSession()
                }

                LaunchedEffect(authState) {
                    when (authState) {
                        is AuthState.Success -> currentScreen = "dashboard"
                        else -> {
                            if (currentScreen != "login" && currentScreen != "register") {
                                currentScreen = "welcome"
                            }
                        }
                    }
                }

                when (currentScreen) {
                    "welcome" -> {
                        WelcomeScreen(
                            onLoginClick = { currentScreen = "login" },
                            onRegisterClick = { currentScreen = "register" }
                        )
                    }
                    "login" -> {
                        LoginScreen(
                            onLoginClick = { username, password ->
                                authViewModel.login(username, password)
                            },
                            onBackClick = { currentScreen = "welcome" }
                        )
                    }
                    "register" -> {
                        RegisterScreen(
                            onRegisterClick = { username, password ->
                                authViewModel.register(username, password)
                            },
                            onBackClick = { currentScreen = "welcome" }
                        )
                    }
                    "dashboard" -> {
                        val user = (authState as? AuthState.Success)?.profile
                        DashboardScreen(
                            viewModel = dashboardViewModel,
                            username = user?.username ?: "Usuario",
                            onLogoutClick = {
                                authViewModel.logout()
                                currentScreen = "welcome"
                            }
                        )
                    }
                }
            }
        }
    }
}