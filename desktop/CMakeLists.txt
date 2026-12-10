cmake_minimum_required(VERSION 3.21)
project(tianyan-shell VERSION 1.0.0 LANGUAGES CXX)

# 天眼电子教室 · 原生外壳（Qt 6 Widgets）
#
# 该进程只负责界面与本地媒体：课堂服务（发现/名册/协议/文件传输）由 Go 内核
# 提供，两者通过 127.0.0.1 上的 HTTP + WebSocket 通信。详见 docs/HYBRID.md。

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_AUTOMOC ON)
set(CMAKE_AUTORCC ON)
set(CMAKE_INCLUDE_CURRENT_DIR ON)

find_package(Qt6 6.5 REQUIRED COMPONENTS Widgets WebSockets Network)

# macOS 上 Qt 6 的链接接口仍带着已废弃的 AGL.framework（macOS 10.14 起移除），
# 新版 SDK 会直接报 `ld: framework 'AGL' not found`。这里把它从接口里摘掉。
if (APPLE)
    foreach(qt_target Qt6::Gui Qt6::Widgets Qt6::OpenGL Qt6::OpenGLWidgets
                      Qt6::Network Qt6::WebSockets)
        if (TARGET ${qt_target})
            get_target_property(_qt_libs ${qt_target} INTERFACE_LINK_LIBRARIES)
            if (_qt_libs)
                list(FILTER _qt_libs EXCLUDE REGEX "AGL(\\.framework)?$")
                set_target_properties(${qt_target} PROPERTIES
                    INTERFACE_LINK_LIBRARIES "${_qt_libs}")
            endif()
        endif()
    endforeach()
endif()

add_executable(tianyan-shell WIN32
    src/main.cpp
    src/mainwindow.h
    src/mainwindow.cpp
    src/apiclient.h
    src/apiclient.cpp
    src/studentgrid.h
    src/studentgrid.cpp
    src/pages.h
    src/pages.cpp
    src/volumeslider.h
    src/volumeslider.cpp
    src/remoteview.h
    src/remoteview.cpp
    src/theme.h
)

target_link_libraries(tianyan-shell PRIVATE
    Qt6::Widgets
    Qt6::WebSockets
    Qt6::Network
)

if (WIN32)
    target_sources(tianyan-shell PRIVATE win/tianyan.rc)
endif()

# 便携布局：与 teacher.exe 同级（内核会自动查找 tianyan-shell）。
install(TARGETS tianyan-shell RUNTIME DESTINATION .)
