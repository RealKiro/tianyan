#include <QApplication>
#include <QCommandLineOption>
#include <QCommandLineParser>
#include <QFont>

#include "mainwindow.h"
#include "theme.h"

int main(int argc, char *argv[])
{
    QApplication app(argc, argv);
    QApplication::setApplicationName(QStringLiteral("天眼电子教室"));
    QApplication::setOrganizationName(QStringLiteral("TianYan"));
    QApplication::setApplicationVersion(QStringLiteral("1.0.0"));

    QCommandLineParser parser;
    parser.setApplicationDescription(QStringLiteral("天眼电子教室 原生教师端外壳"));
    parser.addHelpOption();
    parser.addVersionOption();
    QCommandLineOption urlOption(
        {QStringLiteral("u"), QStringLiteral("url")},
        QStringLiteral("Go 内核地址，例如 http://127.0.0.1:8080"),
        QStringLiteral("url"), QStringLiteral("http://127.0.0.1:8080"));
    parser.addOption(urlOption);
    parser.process(app);

    app.setStyleSheet(theme::styleSheet());

    MainWindow window(QUrl(parser.value(urlOption)));
    window.show();
    return app.exec();
}
