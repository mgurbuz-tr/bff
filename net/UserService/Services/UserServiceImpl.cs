using Grpc.Core;

namespace UserService.Services;

public class UserServiceImpl : UserService.UserServiceBase
{
    public override Task<UserList> GetUsers(Empty request, ServerCallContext context)
    {
        var users = new UserList();
        users.Users.AddRange(new[]
        {
            new User { Id = "1", Name = "Ali" },
            new User { Id = "2", Name = "Ayşe" },
            new User { Id = "3", Name = "Mehmet" }
        });

        return Task.FromResult(users);
    }
}