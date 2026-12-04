package overlays

func init() {
	// Creating an AWS ECS service waits for it to reach a steady state, which can
	// take minutes. Registering it makes Create return once its identifier is known,
	// and makes resources that depend on the service wait for that steady state
	// before they deploy. Update still blocks until the operation completes.
	RegisterStabiliseRequired("aws/ecs/service")
}
