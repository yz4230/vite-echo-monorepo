import { useMutation, useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useId } from "react";
import client from "@/api/client";
import type { components } from "@/api/schema";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

export const Route = createFileRoute("/")({
	component: App,
});

function App() {
	const pets = useQuery({
		queryKey: ["pets"],
		queryFn: () => client.GET("/pets").then((res) => res.data),
	});

	const createPet = useMutation({
		mutationFn: (body: components["schemas"]["CreatePet"]) =>
			client.POST("/pets", { body }),
		onSuccess: () => pets.refetch(),
	});

	const deletePet = useMutation({
		mutationFn: (petId: number) =>
			client.DELETE("/pets/{id}", { params: { path: { id: petId } } }),
		onSuccess: () => pets.refetch(),
	});

	const onSubmit = async (e: React.FormEvent) => {
		e.preventDefault();
		const target = e.target as HTMLFormElement;
		const formData = new FormData(target);
		const name = formData.get("name") as string;
		await createPet.mutateAsync({
			name,
			photoUrls: [],
			tags: [],
			status: "available",
		});
		target.reset();
	};

	const nameId = useId();

	return (
		<div className="flex flex-col gap-4 px-4 w-lg">
			<div className="flex flex-col border p-4 rounded-md">
				<h2 className="text-lg font-bold">Pets</h2>
				{pets.data && pets.data.length === 0 && (
					<div className="text-muted-foreground text-sm">No pets</div>
				)}
				{pets.data && pets.data.length > 0 && (
					<ul className="pl-6">
						{pets.data?.map((pet) => (
							<li key={pet.id} className="list-disc flex items-center gap-2">
								<span>{pet.name}</span>
								<button
									type="button"
									onClick={() => deletePet.mutate(pet.id)}
									className="underline text-red-600 text-sm"
								>
									Delete
								</button>
							</li>
						))}
					</ul>
				)}
			</div>
			<div className="flex flex-col border p-4 rounded-md">
				<h2 className="text-lg font-bold">Add Pet</h2>
				<form onSubmit={onSubmit} className="flex flex-col gap-4 mt-4">
					<div className="flex flex-col gap-1">
						<Label htmlFor={nameId}>Name</Label>
						<Input id={nameId} name="name" required />
					</div>
					<Button type="submit" disabled={createPet.isPending}>
						{createPet.isPending ? "Adding..." : "Add Pet"}
					</Button>
				</form>
			</div>
		</div>
	);
}
