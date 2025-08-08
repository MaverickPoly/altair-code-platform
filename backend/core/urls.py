from django.urls import path, include
from rest_framework.routers import DefaultRouter
from .views import (
    ProfileViewSet, ArticleViewSet, LanguageViewSet, CourseViewSet,
    LessonViewSet, CompletedLessonViewSet, CommentViewSet, RegisterView
)

router = DefaultRouter()
router.register(r'profiles', ProfileViewSet)
router.register(r'articles', ArticleViewSet)
router.register(r'languages', LanguageViewSet)
router.register(r'courses', CourseViewSet)
router.register(r'lessons', LessonViewSet)
router.register(r'completed-lessons', CompletedLessonViewSet)
router.register(r'comments', CommentViewSet)

urlpatterns = [
    path('', include(router.urls)),
    path('register/', RegisterView.as_view(), name='register'),
]
