package app.omnimail.android.di

import android.content.Context
import androidx.compose.runtime.staticCompositionLocalOf
import app.omnimail.android.mock.MockOmniMailRepositoryBundle
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.data.OmniMailDataModule

/**
 * 应用级依赖注入容器。
 *
 * 运行时通过 [fromContext] 绑定 `:core:data` 的真实 Room 加密数据库、FTS4 检索与 Keystore 凭据盒实现；
 * Compose 预览与纯 JVM 单元测试仍可使用无参构造默认回退至 [MockOmniMailRepositoryBundle]。
 */
class OmniAppContainer(
    val repositories: OmniMailRepositoryBundle = MockOmniMailRepositoryBundle()
) {
    companion object {
        fun fromContext(context: Context, seedDemoDataIfEmpty: Boolean = true): OmniAppContainer =
            OmniAppContainer(
                repositories = OmniMailDataModule.createRepositoryBundle(
                    context = context.applicationContext,
                    seedDemoDataIfEmpty = seedDemoDataIfEmpty
                )
            )
    }
}

val LocalOmniContainer = staticCompositionLocalOf { OmniAppContainer() }
