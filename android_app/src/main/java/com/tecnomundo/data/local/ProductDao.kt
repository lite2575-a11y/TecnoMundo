package com.tecnomundo.data.local
import androidx.room.Dao
import androidx.room.Delete
import androidx.room.Insert
import androidx.room.Query
import androidx.room.Update
import com.tecnomundo.data.model.Product
import kotlinx.coroutines.flow.Flow
@Dao
interface ProductDao {
    @Query("SELECT * FROM products ORDER BY id DESC")
    fun getAllProducts(): Flow<List<Product>>
    @Query("SELECT * FROM products WHERE name LIKE '%' || :query || '%' ORDER BY id DESC")
    fun searchProducts(query: String): Flow<List<Product>>
    @Insert
    suspend fun insertProduct(product: Product): Long
    @Update
    suspend fun updateProduct(product: Product)
    @Delete
    suspend fun deleteProduct(product: Product)
    @Query("SELECT * FROM products WHERE id = :id")
    suspend fun getProductById(id: Int): Product?
}
