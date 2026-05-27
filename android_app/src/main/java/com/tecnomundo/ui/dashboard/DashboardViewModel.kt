package com.tecnomundo.ui.dashboard

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnomundo.data.model.Product
import com.tecnomundo.data.repository.ProductRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.launch

class DashboardViewModel(
    private val productRepository: ProductRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<DashboardState>(DashboardState.Loading)
    val uiState: StateFlow<DashboardState> = _uiState.asStateFlow()
    
    private var currentQuery: String = ""

    init {
        loadProducts()
    }

    fun loadProducts() {
        _uiState.value = DashboardState.Loading
        viewModelScope.launch {
            if (currentQuery.isBlank()) {
                productRepository.getAllProducts().collectLatest { products ->
                    _uiState.value = DashboardState.Success(products)
                }
            } else {
                searchProducts(currentQuery)
            }
        }
    }

    fun searchProducts(query: String) {
        currentQuery = query
        _uiState.value = DashboardState.Loading
        viewModelScope.launch {
            if (query.isBlank()) {
                loadProducts()
            } else {
                productRepository.searchProducts(query).collectLatest { products ->
                    _uiState.value = DashboardState.Success(products)
                }
            }
        }
    }

    fun saveProduct(product: Product) {
        viewModelScope.launch {
            val result = if (product.id == 0) {
                productRepository.addProduct(product)
            } else {
                productRepository.updateProduct(product)
            }
            result.onSuccess {
                loadProducts()
            }.onFailure { error ->
                _uiState.value = DashboardState.Error(error.message ?: "Error al guardar")
            }
        }
    }

    fun deleteProduct(product: Product) {
        viewModelScope.launch {
            productRepository.deleteProduct(product)
                .onSuccess { loadProducts() }
                .onFailure { error ->
                    _uiState.value = DashboardState.Error(error.message ?: "Error al eliminar")
                }
        }
    }

    fun clearSearch() {
        currentQuery = ""
        loadProducts()
    }
}