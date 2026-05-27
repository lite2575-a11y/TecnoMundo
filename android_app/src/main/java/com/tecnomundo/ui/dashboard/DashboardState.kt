package com.tecnomundo.ui.dashboard

import com.tecnomundo.data.model.Product

sealed interface DashboardState {
    object Loading : DashboardState
    data class Success(val products: List<Product>) : DashboardState
    data class Error(val message: String) : DashboardState
}