package task

// Access represents the special permissions given to the network.
type Access string

const (
	// AccessPlayer grants players access to the network.
	AccessPlayer Access = "player"
	// AccessInternet grants the network access to the internet.
	AccessInternet Access = "internet"
)

// Network describes a networks and its access permissions.
type Network struct {
	// Name is the network's name, it must be unique for the task.
	Name string `json:"name" yaml:"name" validate:"required,rfc1123"`
	// Access is a set of permissions granted to the network. Defaults to [].
	Access []Access `json:"access,omitempty" yaml:"access,omitempty" validate:"omitempty,dive,oneof=player internet"`
}

// Environment describes the key and value of the environment.
type Environment struct {
	// Name is the name of the environment variable.
	Name string `json:"name" yaml:"name"`
	// Value is the value of the environment variable.
	Value string `json:"value" yaml:"value"`
}

// Limit describes the resource limits for the container.
type Limit struct {
	// RAM is the memory limit of the container, in bytes. Defaults to 128Mi.
	RAM string `json:"ram,omitempty" yaml:"ram,omitempty" validate:"omitempty,size"`
	// CPU is the CPU core limit of the container. Defaults to 1.
	CPU string `json:"cpu,omitempty" yaml:"cpu,omitempty" validate:"omitempty,cpu"`
	// EphemeralStorage is the epehemeral storage limit of the container. Defaults to 128Mi.
	EphemeralStorage string `json:"ephemeral_storage" yaml:"ephemeral_storage" validate:"omitempty,size"`
}

// Image describes the image used for the container.
type Image struct {
	// Name is the name of the image.
	Name string `json:"name" yaml:"name" validate:"required"`
	// Registry is the registry to be used for the image.
	Registry string `json:"registry,omitempty" yaml:"registry,omitempty" validate:"omitempty"`
	// Tag is the tag to be used for the image. Defaults to the task version.
	Tag string `json:"tag,omitempty" yaml:"tag,omitempty" validate:"omitempty"`

	// Context is the build context of the image.
	Context string `json:"context,omitempty" yaml:"context,omitempty" validate:"omitempty"`
	// BuildArgs is a list of environment variabled to pass to the container building process.
	BuildArgs []Environment `json:"build_args,omitempty" yaml:"build_args,omitempty" validate:"omitempty"`
}

// Pod describes a pod that is used for the task.
type Pod struct {
	// Name is the name of the pod.
	Name string `json:"name" yaml:"name" validate:"required,rfc1123"`
	// Visible is whether the pod should be visible to the end-user.
	Visible bool `json:"visible,omitempty" yaml:"visible,omitempty" validate:"omitempty"`
	// Image is the image used by the pod.
	Image Image `json:"image" yaml:"image" validate:"required"`
	// Limits is the limits to be used by the pod.
	Limits Limit `json:"limits" yaml:"limits" validate:"omitempty"`
	// Networks is the networks to connect the pod to.
	Networks []string `json:"networks" yaml:"networks" validate:"required,min=1,dive,rfc1123"`
	// Environment is the list of environment variables to set for the pod.
	Environment []Environment `json:"env,omitempty" yaml:"env,omitempty" validate:"omitempty"`
}

// TaskMeta describes metadata about the task.
type TaskMeta struct {
	// Name is the public name of the task.
	Name string `json:"name" yaml:"name" validate:"required"`
	// Description is the public description of the task.
	Description string `json:"description,omitempty" yaml:"description,omitempty" validate:"omitempty"`
	// Flag is the flag of the task.
	Flag string `json:"flag,omitempty" yaml:"flag,omitempty" validate:"omitempty"`
}
