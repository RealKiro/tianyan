// 线性音量滑块。
//
// Qt 默认的 QSlider 在点击轨道时只做 pageStep 跳变，拖动也只跟随滑块手柄，
// 用鼠标拖起来像"不线性"。这里改成：按下任意位置即跳转，拖动时按像素线性
// 映射到 0..100，符合极域音量条的交互。
#pragma once

#include <QSlider>

class VolumeSlider : public QSlider {
    Q_OBJECT

public:
    explicit VolumeSlider(QWidget *parent = nullptr);

protected:
    void mousePressEvent(QMouseEvent *event) override;
    void mouseMoveEvent(QMouseEvent *event) override;
    void mouseReleaseEvent(QMouseEvent *event) override;
    void paintEvent(QPaintEvent *event) override;

private:
    void applyPosition(int x);
};
