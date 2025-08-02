using Grpc.Core;
using UserXCourseService;

namespace UserXCourseService.Services;

public class UserXCourseServiceImpl : UserXCourseService.UserXCourseServiceBase
{
    public override Task<UserXCourseList> GetUserXCourses(Empty request, ServerCallContext context)
    {
        var relations = new UserXCourseList();
        relations.UserXCourses.AddRange(new[]
        {
            new UserXCourse { UserId = "1", CourseId = "c1" },
            new UserXCourse { UserId = "1", CourseId = "c2" },
            new UserXCourse { UserId = "2", CourseId = "c2" },
            new UserXCourse { UserId = "3", CourseId = "c1" },
            new UserXCourse { UserId = "3", CourseId = "c3" }
        });

        return Task.FromResult(relations);
    }
}
