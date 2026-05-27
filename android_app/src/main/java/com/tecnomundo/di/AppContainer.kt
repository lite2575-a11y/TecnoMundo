package com.tecnomundo.di
import android.content.Context
import com.tecnomundo.data.local.AppDatabase
import com.tecnomundo.data.repository.AuthRepository
import com.tecnomundo.data.repository.ProductRepository
class AppContainer(private val context: Context) {
    private val database = AppDatabase.getDatabase(context)
    val authRepository: AuthRepository by lazy {
        AuthRepository(database.userDao())
    }
    val productRepository: ProductRepository by lazy {
        ProductRepository(context)
    }
}
