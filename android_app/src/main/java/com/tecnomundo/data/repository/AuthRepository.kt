package com.tecnomundo.data.repository
import com.tecnomundo.data.local.UserDao
import com.tecnomundo.data.model.User
import at.favre.lib.crypto.bcrypt.BCrypt
data class UserProfile(val id: Int, val username: String)
class AuthRepository(private val userDao: UserDao) {
    var authUserId: Int? = null
    var authUsername: String? = null
    suspend fun login(username: String, password: String): Result<Boolean> {
        val user = userDao.getUserByUsername(username)
        return if (user != null && BCrypt.verifyer().verify(password.toCharArray(), user.password).verified) {
            authUserId = user.id
            authUsername = user.username
            Result.success(true)
        } else {
            Result.failure(Exception("Usuario o contraseña incorrectos"))
        }
    }
    suspend fun register(username: String, password: String): Result<String> {
        if (userDao.userExists(username) > 0) {
            return Result.failure(Exception("YA USTED SE REGISTRO"))
        }
        val hashedPassword = BCrypt.withDefaults().hashToString(12, password.toCharArray())
        userDao.insertUser(User(username = username, password = hashedPassword))
        return Result.success("Registro exitoso")
    }
    suspend fun logout() {
        authUserId = null
        authUsername = null
    }
    fun isLoggedIn(): Boolean = authUserId != null
    fun getCurrentUser(): UserProfile? {
        return authUserId?.let { UserProfile(it, authUsername ?: "") }
    }
}
