package com.tecnomundo.data.repository
import android.content.Context
import com.tecnomundo.data.local.AppDatabase
import com.tecnomundo.data.model.Product
import kotlinx.coroutines.flow.Flow
class ProductRepository(context: Context) {
    private val productDao = AppDatabase.getDatabase(context).productDao()
    fun getAllProducts(): Flow<List<Product>> = productDao.getAllProducts()
    fun searchProducts(query: String): Flow<List<Product>> = productDao.searchProducts(query)
    suspend fun addProduct(product: Product): Result<Boolean> {
        return try {
            productDao.insertProduct(product)
            Result.success(true)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    suspend fun updateProduct(product: Product): Result<Boolean> {
        return try {
            productDao.updateProduct(product)
            Result.success(true)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
    suspend fun deleteProduct(product: Product): Result<Boolean> {
        return try {
            productDao.deleteProduct(product)
            Result.success(true)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}
