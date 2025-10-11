import "@typespec/http";

using Http;
@service(#{ title: "Petstore" })
namespace PetstoreService;

enum PetStatus {
  Available: "available",
  Pending: "pending",
  Sold: "sold",
}

model Pet {
  @visibility(Lifecycle.Read)
  id: int64;

  name: string;
  photoUrls: string[];
  tags: string[];
  status: PetStatus;
}

@route("/pets")
interface Pets {
  @post create(@body body: Create<Pet>): Pet & CreatedResponse;
  @get list(): Pet[];
  @get get(@path id: int64): Pet | Http.NotFoundResponse;
  @put update(
    @path id: int64,
    @body body: Update<Pet>,
  ): Pet | Http.NotFoundResponse;
  @delete delete(
    @path id: int64,
  ): Http.NoContentResponse | Http.NotFoundResponse;
}
