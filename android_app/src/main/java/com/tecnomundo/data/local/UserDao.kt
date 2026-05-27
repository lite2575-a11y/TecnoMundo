package com.tecnomundo.data.local
import androidx.room.Dao
import androidx.room.Insert
import androidx.room.Query
import com.tecnomundo.data.model.User
@Dao
interface UserDao {
    @Query("SELECT * FROM users WHERE username = :username")
    suspend fun getUserByUsername(username: String): User?
    @Insert
    suspend fun insertUser(user: User): Long
    @Query("SELECT COUNT(*) FROM users WHERE username = :username")
    suspend fun userExists(username: String): Int
}
