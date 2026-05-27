package com.tecnomundo
import android.app.Application
import com.tecnomundo.di.AppContainer
class TecnoApplication : Application() {
    lateinit var container: AppContainer
    override fun onCreate() {
        super.onCreate()
        container = AppContainer(applicationContext)
    }
}
