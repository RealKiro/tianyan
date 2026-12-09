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
